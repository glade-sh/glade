package vm

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

const readOnlyApplicationDMLStatus = "INSERT_UPDATE_DELETE_NOT_ALLOWED_DURING_MAINTENANCE"

func (vm *VM) databaseGetUpdated(args []Value) (Value, error) {
	start, end, err := databaseSyncWindow(args[1], args[2], "Database.getUpdated")
	if err != nil {
		return Null, err
	}
	ids := make([]string, 0)
	if object, ok := vm.databaseSyncObject(args[0].Text); ok {
		for id, record := range object.Records {
			if record.System.IsDeleted {
				continue
			}
			stamp, ok := databaseSyncRecordStamp(record)
			if !ok || !databaseSyncStampInWindow(stamp, start, end) {
				continue
			}
			ids = append(ids, string(id))
		}
	}
	sort.Strings(ids)
	values := make([]Value, 0, len(ids))
	for _, id := range ids {
		values = append(values, platformScalar("Id", id))
	}
	updated := Object("Database.GetUpdatedResult")
	updated.Fields["ids"] = List(values...)
	updated.Fields["latestDateCovered"] = platformScalar("Date", formatPlatformDate(end))
	return updated, nil
}

func (vm *VM) databaseGetDeleted(args []Value) (Value, error) {
	start, end, err := databaseSyncWindow(args[1], args[2], "Database.getDeleted")
	if err != nil {
		return Null, err
	}
	records := make([]Value, 0)
	var earliest time.Time
	if object, ok := vm.databaseSyncObject(args[0].Text); ok {
		ids := make([]string, 0)
		byID := make(map[string]storage.Record)
		for id, record := range object.Records {
			if !record.System.IsDeleted {
				continue
			}
			stamp, ok := databaseSyncRecordStamp(record)
			if !ok {
				continue
			}
			if earliest.IsZero() || stamp.Before(earliest) {
				earliest = stamp
			}
			if stamp.Before(start) || !stamp.Before(end) {
				continue
			}
			rawID := string(id)
			ids = append(ids, rawID)
			byID[rawID] = record
		}
		sort.Strings(ids)
		for _, id := range ids {
			record := byID[id]
			stamp, _ := databaseSyncRecordStamp(record)
			deleted := Object("Database.DeletedRecord")
			deleted.Fields["id"] = platformScalar("Id", id)
			deleted.Fields["deletedDate"] = platformScalar("Datetime", formatPlatformDatetime(stamp))
			records = append(records, deleted)
		}
	}
	deleted := Object("Database.GetDeletedResult")
	deleted.Fields["deletedRecords"] = List(records...)
	if earliest.IsZero() {
		deleted.Fields["earliestDateAvailable"] = Null
	} else {
		deleted.Fields["earliestDateAvailable"] = platformScalar("Date", formatPlatformDate(earliest))
	}
	deleted.Fields["latestDateCovered"] = platformScalar("Date", formatPlatformDate(end))
	return deleted, nil
}

func (vm *VM) databaseSyncObject(name string) (storage.ObjectState, bool) {
	if vm.Org == nil {
		return storage.ObjectState{}, false
	}
	objectName := strings.TrimSpace(name)
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	return object, ok
}

func databaseSyncWindow(startValue, endValue Value, label string) (time.Time, time.Time, error) {
	start, err := parsePlatformDatetime(startValue)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%s expects start Datetime: %w", label, err)
	}
	end, err := parsePlatformDatetime(endValue)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%s expects end Datetime: %w", label, err)
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("%s end Datetime must not be before start Datetime", label)
	}
	return start, end, nil
}

func databaseSyncRecordStamp(record storage.Record) (time.Time, bool) {
	stamp := strings.TrimSpace(record.System.SystemModstamp)
	if stamp == "" {
		stamp = strings.TrimSpace(record.System.LastModifiedDate)
	}
	if stamp == "" {
		return time.Time{}, false
	}
	parsed, err := parsePlatformDatetimeText(stamp)
	if err != nil {
		return time.Time{}, false
	}
	return parsed.UTC(), true
}

func databaseSyncStampInWindow(stamp, start, end time.Time) bool {
	return !stamp.Before(start) && !stamp.After(end)
}

func (vm *VM) executeDatabaseDML(op string, args []Value, result *Result) (Value, error) {
	defaultUpdateOverload := len(args) == 1 || (len(args) == 2 && args[1].Kind == ValueBool)
	return vm.executeDatabaseDMLWithOptions(op, args, result, databaseDMLEntry{historyTestSeed: true, updateRowEnvelope: defaultUpdateOverload, ordinaryDatabaseCall: true})
}

func (vm *VM) executeDatabaseDMLWithHistoryTestSeed(op string, args []Value, result *Result, historyTestSeed, ordinaryDatabaseCall bool) (Value, error) {
	return vm.executeDatabaseDMLWithOptions(op, args, result, databaseDMLEntry{historyTestSeed: historyTestSeed, ordinaryDatabaseCall: ordinaryDatabaseCall})
}

type databaseDMLEntry struct {
	historyTestSeed          bool
	updateRowEnvelope        bool
	ordinaryDatabaseCall     bool
	unmeteredImmediateInsert bool
}

func (vm *VM) executeDatabaseDMLWithOptions(op string, args []Value, result *Result, entry databaseDMLEntry) (Value, error) {
	ordinaryDatabaseCall := entry.ordinaryDatabaseCall
	traceStart, traceStartedAt := traceSpanStart(result)
	if len(args) == 0 || len(args) > 4 {
		return Null, fmt.Errorf("Database.%s expects records, optional external id field, and optional allOrNone", op)
	}
	if op == "upsert" {
		if value, handled, err := vm.fieldKeyUpsertTokenPreflight(args); handled || err != nil {
			return value, err
		}
	}
	allOrNone := true
	externalIDField := ""
	dmlMode := vm.defaultAccessLevelMode()
	accessLevel := Value{}
	dmlOptions := dml.Options{UnmeteredImmediateInsert: entry.unmeteredImmediateInsert}
	if len(args) >= 2 {
		if args[1].Kind == ValueBool {
			allOrNone = args[1].Bool
		} else if isDatabaseDMLOptionsValue(args[1]) {
			// The DMLOptions overload returns SaveResult rows unless the
			// caller explicitly enables OptAllOrNone. This differs from the
			// no-options Database DML overload, whose default is all-or-none.
			allOrNone = databaseDMLOptionsAllOrNone(args[1], false)
		} else if isDatabaseAccessLevelValue(args[1]) {
			dmlMode = databaseAccessLevelSecurityMode(args[1])
			accessLevel = args[1]
		} else if op == "upsert" {
			field, err := vm.externalIDFieldName(args[1])
			if err != nil {
				return Null, err
			}
			externalIDField = field
		} else {
			return Null, fmt.Errorf("Database.%s allOrNone expects Boolean", op)
		}
	}
	if len(args) == 3 {
		if args[2].Kind == ValueNull && op != "upsert" {
			return Null, newExceptionError("NullPointerException", "Argument 3 cannot be null")
		}
		if isDatabaseAccessLevelValue(args[2]) {
			dmlMode = databaseAccessLevelSecurityMode(args[2])
			accessLevel = args[2]
		} else if op != "upsert" {
			return Null, fmt.Errorf("Database.%s expects at most records and allOrNone", op)
		} else if args[2].Kind == ValueBool {
			allOrNone = args[2].Bool
		} else {
			return Null, fmt.Errorf("Database.%s allOrNone expects Boolean", op)
		}
	}
	if len(args) == 4 {
		if op != "upsert" {
			return Null, fmt.Errorf("Database.%s expects at most records, allOrNone, and AccessLevel", op)
		}
		if args[2].Kind != ValueBool {
			return Null, fmt.Errorf("Database.%s allOrNone expects Boolean", op)
		}
		if !isDatabaseAccessLevelValue(args[3]) {
			return Null, fmt.Errorf("Database.%s AccessLevel overload expects AccessLevel", op)
		}
		allOrNone = args[2].Bool
		dmlMode = databaseAccessLevelSecurityMode(args[3])
		accessLevel = args[3]
	}
	idListInput := false
	if args[0].Kind == ValueList && len(args[0].Coll.GetList()) > 0 {
		first := args[0].Coll.GetList()[0]
		idListInput = first.Kind == ValueString || first.Kind == ValueObject && strings.EqualFold(first.Type, "Id")
	}
	explicitAllOrNoneIDList := idListInput && len(args) == 3 && args[1].Kind == ValueBool
	convertedDeleteIDs := false
	if op == "delete" || op == "undelete" {
		records, ok := vm.deleteIDsToSObjects(args[0])
		if ok {
			if op == "delete" && records.Kind == ValueList {
				// NATIVE dml_row_order/org.tsv many. Resolving the IDs
				// must not turn their collection into a generic record list.
				records.Runtime = runtimeObjectType(args[0])
			}
			args[0] = records
			convertedDeleteIDs = true
		}
	}
	if isDatabaseAccessLevelValue(accessLevel) {
		if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
			return Null, err
		}
	}
	if op == "delete" {
		if err := vm.requireDeleteIDs(args[0], dmlMode); err != nil {
			return Null, err
		}
	}
	// Saved Developer tests at APIs 50–68 capture partial ObjectPermissions inserts
	// before and after Test.startTest().
	if op == "insert" && len(args) == 2 && args[1].Kind == ValueBool && !allOrNone &&
		args[0].Kind == ValueList && strings.EqualFold(runtimeObjectType(args[0]), "List<ObjectPermissions>") &&
		vm.currentMethod.ClassName != "" && vm.currentAsyncKind == "" && vm.defaultDeveloperFieldTest() && !vm.testContext.Draining {
		api, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
		dmlOptions.ValidateSparseObjectPermissions = known && api >= 50 && api <= 68
	}
	// NATIVE partial_insert_neighbors/org.tsv:2-5. Even a refused row
	// participates in the identity check, before any other row can save.
	if op == "insert" && !allOrNone && args[0].Kind == ValueList && repeatedInsertInstance(args[0]) {
		if !entry.unmeteredImmediateInsert {
			if err := vm.chargeAccountPermissionDML(len(args[0].Coll.GetList())); err != nil {
				return Null, err
			}
		}
		if err := validateDMLListEntries(args[0]); err != nil {
			return Null, err
		}
		return Null, newExceptionError("System.ListException", "Before Insert or Upsert list must not have two identically equal elements")
	}
	// Access checks see the remaining rows. Keep failures in original
	// positions and send the whole list to the save pipeline.
	checked := args[0]
	refusals, remaining := vm.setupInsertRowRefusals(op, args[0], allOrNone, idListInput, dmlMode)
	inputRows := func(results []dml.Result) []dml.Result {
		if refusals == nil {
			return results
		}
		return mergeDMLResults(refusals, results)
	}
	refuseRows := func(failures []*dml.Result) {
		if refusals == nil {
			refusals = make([]dml.Result, len(failures))
		}
		for i, failure := range failures {
			if failure != nil && refusals[i].Error == "" {
				refusals[i] = *failure
			}
		}
		checked = setupInsertRowsRemaining(args[0], refusals)
	}
	if refusals != nil {
		if err := validateDMLListEntries(args[0]); err != nil {
			if chargeErr := vm.chargeDMLStatement(len(args[0].Coll.GetList())); chargeErr != nil {
				return Null, chargeErr
			}
			return Null, err
		}
		checked = setupInsertRowsRemaining(args[0], refusals)
	}
	if len(args) >= 2 && isDatabaseDMLOptionsValue(args[1]) && (refusals == nil || remaining != 0) {
		var err error
		dmlOptions, err = vm.databaseDMLOptionsForRecords(op, checked, args[1], ordinaryDatabaseCall)
		if err != nil {
			return Null, err
		}
	}
	if ordinaryDatabaseCall && op == "insert" && len(args) == 2 && args[1].Kind == ValueBool && !allOrNone {
		api := vm.currentSourceExecutionPolicy().APIVersion
		anonymous := vm.inTopLevelAnonymousSource()
		switch args[0].Kind {
		case ValueObject:
			dmlOptions.UTF16ExternalIDInsert = anonymous && !isDatabaseDMLOptionsValue(args[0].Fields[sobjectDMLOptionsField]) &&
				(apexversion.Range{Since: 50, Until: 69}).Allows(api)
			if !isDatabaseAccessLevelValue(accessLevel) {
				dmlOptions.SavedLetterheadAPI = vm.isolatedLetterheadInsertAPI(args[0])
				if dmlOptions.SavedLetterheadAPI == "" && !letterheadRowAcrossAPIs(args[0]) {
					dmlOptions.SavedLetterheadAPI = vm.letterheadRunAsInsertAPI()
					dmlOptions.SavedLetterheadRunAs = dmlOptions.SavedLetterheadAPI != ""
				}
			}
		case ValueList:
			dmlOptions.UTF16ExternalIDInsert = api == "62.0" && (anonymous || methodHasModifier(vm.currentMethod.Modifiers, "IsTest")) &&
				strings.EqualFold(runtimeObjectType(args[0]), "List<WorkOrderLineItem>")
		}
	}
	if ordinaryDatabaseCall && op == "insert" {
		dmlOptions.SavedReferenceAPI = vm.savedReferenceInsertAPI(args, false)
	}
	// The captured stock template inserts: Database.insert(list, false) and
	// Database.insert(list, Boolean, AccessLevel.SYSTEM_MODE).
	if ordinaryDatabaseCall && op == "insert" && len(args) >= 2 && args[0].Kind == ValueList && args[1].Kind == ValueBool &&
		(len(args) == 2 && !allOrNone || len(args) == 3 && isDatabaseAccessLevelValue(accessLevel) && dmlMode == "SYSTEM_MODE") {
		vm.outboundTemplateStockInsertReferences(&dmlOptions)
	}
	if refusals != nil {
		if err := vm.chargeDMLStatement(len(args[0].Coll.GetList())); err != nil {
			return Null, err
		}
		if err := vm.incrementLimit("cpuTime", len(args[0].Coll.GetList())); err != nil {
			return Null, err
		}
		if remaining == 0 {
			// A list of refused rows alone still charges the statement.
			return fieldKeyDMLResultsValue(op, args[0], refusals), nil
		}
		dmlOptions.ApexSetupInsertRowsRefused = true
	} else {
		setupMode := dmlMode
		// Execute Anonymous retains the throwing default for a refused
		// scalar even when saved classes default to user data access.
		if vm.inTopLevelAnonymousSource() && !isDatabaseAccessLevelValue(accessLevel) {
			setupMode = "SYSTEM_MODE"
		}
		// The BusinessHours rows put a method of the anonymous block under the
		// same default (business_hours_writes/org.tsv anon_ids_removes).
		hoursMode := setupMode
		if vm.inAnonymousBlockSource() && !isDatabaseAccessLevelValue(accessLevel) {
			hoursMode = "SYSTEM_MODE"
		}
		if failures, denied, err := vm.businessHoursDMLRefusal(op, args[0], allOrNone, idListInput, hoursMode); err != nil {
			return Null, err
		} else if denied > 0 {
			return vm.saveAllowedRows(op, args[0], failures, denied, externalIDField, dmlOptions, result, dmlMode)
		}
		setupFailures, err := vm.setupObjectDMLRefusal(op, args[0], allOrNone, idListInput, setupMode)
		if err != nil {
			return Null, err
		}
		if len(setupFailures) > 0 {
			return fieldKeyDMLResultsValue(op, args[0], setupFailures), nil
		}
	}
	if failures, denied, err := vm.knowledgeDMLRefusal(op, args[0], allOrNone, idListInput, dmlMode); err != nil {
		return Null, err
	} else if denied > 0 {
		if op != "insert" || args[0].Kind != ValueList {
			return vm.saveAllowedRows(op, args[0], failures, denied, externalIDField, dmlOptions, result, dmlMode)
		}
		refuseRows(failures)
	}
	if value, handled, err := vm.replayDescribeDatabaseDML(op, args, result); handled {
		return value, err
	}
	defaultInsertOverload := len(args) == 1 || (len(args) == 2 && args[1].Kind == ValueBool)
	if ordinaryDatabaseCall && op == "insert" && len(args) == 2 && args[0].Kind == ValueObject && args[1].Kind == ValueBool &&
		!args[1].Bool && !allOrNone && dmlMode == "USER_MODE" && vm.currentSourceExecutionPolicy().APIVersion == "67.0" {
		if failures, handled := vm.userModePartialInsertObjectDenials(args[0], false); handled {
			if err := vm.chargeUserModeInsertPermissionDenial(args[0]); err != nil {
				return Null, err
			}
			return fieldKeyDMLResultsValue(op, args[0], failures), nil
		}
	}
	// Default-mode Database.insert of one record checks loaded read-only
	// constructor defaults like the insert statement: all-or-none throws and
	// a partial call fails the row (finance_transaction_loaded_insert/org.tsv:5,
	// finance_transaction_loaded_matrix/org.tsv:3-4). Larger inputs and call
	// chains that mix source APIs keep the required-field path; no capture
	// covers them.
	if ordinaryDatabaseCall && op == "insert" && defaultInsertOverload && externalIDField == "" &&
		len(dmlAccessRecords(args[0])) == 1 && vm.loadedReadOnlyDefaultUniformChain() {
		if record, objectName, field := vm.loadedReadOnlyDefaultDenial(args[0]); field != "" {
			if allOrNone {
				return Null, userModeFieldDMLException(op, objectName, record, []string{field}, 0)
			}
			if err := vm.chargeDMLPermissionDenial(1, dmlOptions); err != nil {
				return Null, err
			}
			return fieldKeyDMLResultsValue(op, args[0], []dml.Result{userModeFieldDMLRowFailure(op, objectName, record, []string{field})}), nil
		}
	}
	if op == "insert" && defaultInsertOverload && vm.runAsSecureDefaults() {
		if !allOrNone {
			if failures, handled := vm.defaultRunAsInsertFailures(checked); handled {
				return fieldKeyDMLResultsValue(op, args[0], inputRows(failures)), nil
			}
		} else {
			if err := vm.defaultRunAsDMLDenial(op, args[0]); err != nil {
				return Null, err
			}
		}
	}
	if op == "delete" && !allOrNone && len(args) <= 2 && !isDatabaseAccessLevelValue(accessLevel) && vm.runAsSecureDefaults() {
		if failures, handled := vm.defaultRunAsDeleteFailures(args[0]); handled {
			return fieldKeyDMLResultsValue(op, args[0], failures), nil
		}
	}
	if ordinaryDatabaseCall && op == "insert" && len(args) == 3 && args[1].Kind == ValueBool &&
		!args[1].Bool && isDatabaseAccessLevelValue(args[2]) && accessLevelPermissionSetID(args[2]) == "" && !allOrNone && dmlMode == "USER_MODE" {
		if failures, handled := vm.userModePartialInsertObjectDenials(checked, true); handled {
			if err := vm.chargeDMLPermissionDenial(len(dmlAccessRecords(args[0])), dmlOptions); err != nil {
				return Null, err
			}
			return fieldKeyDMLResultsValue(op, args[0], inputRows(failures)), nil
		}
	}
	// Loaded defaults fail their own rows. Keep the full list for the
	// ordinary access, record type and trigger checks on the survivors.
	if ordinaryDatabaseCall && op == "insert" && defaultInsertOverload {
		route := insertDatabaseDefaults
		if len(args) == 2 {
			route = insertDatabaseWithFlag
		}
		if failures, denied := vm.codeKeyedInsertDefaultFailures(args[0], dmlMode, route); denied > 0 {
			if allOrNone {
				return Null, vm.codeKeyedInsertDefaultDenial(args[0], dmlMode, route)
			}
			if args[0].Kind != ValueList {
				return vm.saveAllowedRows(op, args[0], failures, denied, externalIDField, dmlOptions, result, dmlMode)
			}
			refuseRows(failures)
		}
	}
	if dmlMode == "USER_MODE" {
		if ordinaryDatabaseCall && op == "insert" && len(args) == 3 && args[1].Kind == ValueBool &&
			args[1].Bool && isDatabaseAccessLevelValue(args[2]) && allOrNone && externalIDField == "" {
			if err, handled := vm.userModeAllOrNoneInsertObjectDenial(args[0], accessLevel); handled {
				if chargeErr := vm.chargeUserModeInsertPermissionDenial(args[0]); chargeErr != nil {
					return Null, chargeErr
				}
				return Null, err
			}
		}
		// NATIVE partial_user_mode/org.tsv *_plain istest 67.0: without an AccessLevel
		// the rows are refused in the same way.
		defaultPartial := !allOrNone && (op == "update" || op == "delete") && !isDatabaseAccessLevelValue(accessLevel) && vm.runAsSecureDefaults()
		if ordinaryDatabaseCall && (isUserModeAccessLevel(accessLevel) && accessLevelPermissionSetID(accessLevel) == "" || defaultPartial) && externalIDField == "" {
			if !allOrNone {
				failures, denied := vm.explicitRunAsPartialFailures(op, checked, explicitAllOrNoneIDList)
				if denied > 0 && denied == len(failures) {
					if defaultPartial {
						// The refused update counts (person_account_followups/review2/org.tsv
						// api_existing_update test 50.0 to 68.0).
						if err := vm.chargeDMLPermissionDenial(denied, dmlOptions); err != nil {
							return Null, err
						}
					}
					return fieldKeyDMLResultsValue(op, args[0], inputRows(failures)), nil
				}
				if denied > 0 {
					refused := make([]*dml.Result, 0, len(failures))
					for _, row := range inputRows(failures) {
						if row.Error == "" {
							refused = append(refused, nil)
							continue
						}
						refused = append(refused, &row)
					}
					refuseRows(refused)
				}
			} else if op != "upsert" {
				if err := vm.explicitRunAsObjectDMLDenial(op, args[0], explicitAllOrNoneIDList); err != nil {
					return Null, err
				}
			}
		}
		if ordinaryDatabaseCall && op == "insert" && !allOrNone && len(args) == 2 && isDatabaseDMLOptionsValue(args[1]) {
			if fields := vm.leadInsertOptionDeniedFields(args[0]); len(fields) != 0 {
				if err := vm.chargeDMLPermissionDenial(1, dmlOptions); err != nil {
					return Null, err
				}
				failure := userModeFieldDMLRowFailure(op, "Lead", args[0], fields)
				return fieldKeyDMLResultsValue(op, args[0], []dml.Result{failure}), nil
			}
		}
		if err := vm.userModeUpsertKeyFieldDenial(op, args[0], externalIDField, accessLevelPermissionSetID(accessLevel)); err != nil {
			return Null, err
		}
		permissionOp := op
		if ordinaryDatabaseCall && op == "upsert" && (externalIDField == "" || strings.EqualFold(externalIDField, "Id")) && vm.accountPersonAccountsEnabled() {
			records := dmlAccessRecords(args[0])
			scope := accessLevelPermissionSetID(accessLevel)
			newAccounts := len(records) > 0 && vm.currentUserObjectPermissionWithScope("Account", "isAccessible", scope) && vm.currentUserObjectPermissionWithScope("Account", "isCreateable", scope)
			for _, record := range records {
				_, id, hasID := objectFieldValue(record, "Id")
				if record.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(record), "Account") || (hasID && id.Kind != ValueNull) {
					newAccounts = false
					break
				}
			}
			if newAccounts {
				permissionOp = "insert"
			}
		}
		// API 67 default Database calls in runAs use create permission for
		// a new Account upsert and return a row error for a denied update.
		if ordinaryDatabaseCall && !isDatabaseAccessLevelValue(accessLevel) && !allOrNone && externalIDField == "" && vm.runAsSecureDefaults() && (op == "upsert" || op == "update") && vm.accountPersonAccountsEnabled() {
			records := dmlAccessRecords(args[0])
			if len(records) == 1 && records[0].Kind == ValueObject && strings.EqualFold(vm.canonicalSObjectValueType(records[0]), "Account") {
				_, id, hasID := objectFieldValue(records[0], "Id")
				if hasID && id.Kind != ValueNull && vm.currentUserObjectPermission("Account", "isAccessible") && vm.currentUserObjectPermission("Account", "isCreateable") && !vm.currentUserObjectPermission("Account", "isUpdateable") {
					if err := vm.chargeAccountPermissionDML(1); err != nil {
						return Null, err
					}
					return fieldKeyDMLResultsValue(op, args[0], []dml.Result{{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: "DML operation UPDATE not allowed on Account"}}), nil
				}
			}
		}
		if allOrNone && externalIDField == "" {
			if err := vm.databaseAccessLevelDenial(op, args[0], accessLevel, ordinaryDatabaseCall && explicitAllOrNoneIDList); err != nil {
				return Null, err
			}
		}
		// Default-mode Database.insert/update(records, false) returns failed
		// SaveResults for the ordinary custom field policy (native
		// admin_optional_field_api_matrix rows, API 67.0 and 68.0).
		defaultPartialFieldPolicy := ordinaryDatabaseCall && !allOrNone && externalIDField == "" &&
			!isDatabaseAccessLevelValue(accessLevel) && !isDatabaseDMLOptionsValue(args[1])
		if defaultPartialFieldPolicy {
			if failures, handled := vm.duplicateMatchingFieldInsertFailures(permissionOp, checked); handled {
				if err := vm.chargeDMLPermissionDenial(len(dmlAccessRecords(args[0])), dmlOptions); err != nil {
					return Null, err
				}
				return fieldKeyDMLResultsValue(op, args[0], inputRows(failures)), nil
			}
		}
		// A list with earlier refusals checks the surviving rows' fields
		// in the save pipeline.
		if defaultPartialFieldPolicy && refusals == nil {
			if failures, handled := vm.userModeFieldPolicyPartialFailures(permissionOp, args[0]); handled && op == "insert" && args[0].Kind == ValueList {
				refuseRows(failures)
				// The ordinary field policy charges a separate statement
				// when there are also rows to save.
				if len(checked.Coll.GetList()) > 0 {
					if err := vm.incrementLimit("dmlStatements", 1); err != nil {
						return Null, err
					}
				}
			} else if handled {
				denied := 0
				var allowed []Value
				records := dmlAccessRecords(args[0])
				for i, failure := range failures {
					if failure != nil {
						denied++
					} else {
						allowed = append(allowed, records[i])
					}
				}
				rejectedRows := denied
				if len(allowed) == 0 {
					if err := vm.chargeAccountPermissionDML(denied); err != nil {
						return Null, err
					}
					rejectedRows = 0
				}
				var saved []dml.Result
				if len(allowed) > 0 {
					subset := List(allowed...)
					if err := validateDMLListEntries(subset); err != nil {
						return Null, err
					}
					var applyErr error
					saved, applyErr = vm.applyDMLWithRecordAccess(op, subset, false, externalIDField, dmlOptions, result, dmlMode, "", rejectedRows)
					if applyErr != nil {
						return Null, applyErr
					}
				}
				merged := make([]dml.Result, len(failures))
				next := 0
				for i, failure := range failures {
					if failure != nil {
						merged[i] = *failure
					} else {
						merged[i] = saved[next]
						next++
					}
				}
				return fieldKeyDMLResultsValue(op, args[0], merged), nil
			}
		}
		// Other partial calls (explicit USER_MODE, upsert) defer the policy
		// fields to the engine, which fails only the denied rows.
		// Database.insert/update(rows, true, USER_MODE) reports the first
		// field-access failure as exception detail zero, at any input position.
		fieldErrorAtZero := ordinaryDatabaseCall && (op == "insert" || op == "update") &&
			len(args) == 3 && args[1].Kind == ValueBool && allOrNone &&
			isUserModeAccessLevel(accessLevel) && accessLevelPermissionSetID(accessLevel) == ""
		if op == "delete" && defaultPartialFieldPolicy && !idListInput {
			for i, failure := range vm.inactiveUserDeleteFailures(args[0]) {
				if refusals == nil {
					refusals = make([]dml.Result, len(dmlAccessRecords(args[0])))
				}
				if refusals[i].Error == "" {
					refusals[i] = failure
				}
			}
		}
		if err := vm.enforceUserModeDMLAccessSkipping(permissionOp, args[0], accessLevel, !allOrNone, fieldErrorAtZero, refusals, externalIDField); err != nil {
			return Null, err
		}
	}
	if err := validateDMLListEntries(args[0]); err != nil {
		return Null, err
	}
	var traceRecords []storage.Record
	if traceIsEnabled(result) {
		var recordsErr error
		traceRecords, _, recordsErr = vm.recordsFromValueForTrace(args[0])
		if recordsErr != nil {
			return Null, recordsErr
		}
	} else if vm.Org == nil {
		if _, _, recordsErr := vm.recordsFromValue(args[0]); recordsErr != nil {
			return Null, recordsErr
		}
	}
	if op == "insert" {
		dmlOptions.ApexRecordTypeInsertMode = vm.recordTypeDMLMode(dmlMode)
		dmlOptions.ApexCheckPersonRecordTypeGrant = vm.checksPersonRecordTypeGrant()
	}
	if op == "update" {
		dmlOptions.ApexRecordTypeUpdateMode = vm.recordTypeDMLMode(dmlMode)
	}
	dmlOptions.ApexScratchUngrantedRecordTypes = (op == "insert" || op == "update") && vm.scratchUngrantedRecordTypesApply()
	dmlOptions.ApexScratchUngrantedRecordTypeChecks = (op == "insert" || op == "update") && vm.scratchUngrantedRecordTypeChecksApply()
	// Only the create branch of an upsert runs insert validation.
	dmlOptions.ApexRejectNullPersonRecordType = ordinaryDatabaseCall && (op == "insert" || (op == "upsert" && (externalIDField == "" || strings.EqualFold(externalIDField, "Id"))))
	dmlOptions.AllowTestHistoryInsert = entry.historyTestSeed && op == "insert" && vm.allowTestHistoryInsert()
	dmlOptions.UpdateSharingReadOnly = ordinaryDatabaseCall && op == "update" && args[0].Kind == ValueObject &&
		(len(args) == 1 || len(args) == 2 && args[1].Kind == ValueBool && !allOrNone)
	dmlOptions.ExplicitUserMode = isUserModeAccessLevel(accessLevel)
	if ordinaryDatabaseCall && op == "update" && len(args) == 3 && args[1].Kind == ValueBool &&
		dmlOptions.ExplicitUserMode && accessLevelPermissionSetID(accessLevel) == "" &&
		strings.EqualFold(runtimeObjectType(args[0]), "List<Case>") && vm.deployedPrivateCaseUpdate() {
		dmlOptions.UpdateSharingReadOnly = true
	}
	dmlOptions.ExplicitUserModePartialRecord = dmlOptions.ExplicitUserMode && !allOrNone && args[0].Kind == ValueObject
	savedCaptured, savedExplicit := vm.runAsRecordAccessCaptured, vm.explicitUserModeDML
	vm.runAsRecordAccessCaptured = isUserModeAccessLevel(accessLevel) || !allOrNone && op == "update" && args[0].Kind == ValueList
	vm.explicitUserModeDML = isUserModeAccessLevel(accessLevel)
	savedEntry := vm.dmlEntryKind
	vm.dmlEntryKind = dmlEntryDatabase
	if !allOrNone && !isUserModeAccessLevel(accessLevel) {
		vm.dmlEntryKind = dmlEntryDatabasePartial
	}
	args = slices.Clone(args)
	args[0] = args[0].asOfNow() // The results follow the rows of the call.
	results, err := vm.applyDMLWithRowFailures(op, args[0], allOrNone, externalIDField, dmlOptions, result, dmlMode, accessLevelPermissionSetID(accessLevel), 0, refusals)
	vm.runAsRecordAccessCaptured, vm.explicitUserModeDML, vm.dmlEntryKind = savedCaptured, savedExplicit, savedEntry
	appendDurationTraceLazy(result, "apex.dml."+op, "apex.dml", traceStart, traceDurationSince(traceStartedAt), func() map[string]any {
		return vm.traceDMLArgs(op, traceRecords, len(traceRecords))
	})
	if err != nil {
		// The captured singleton partial insert returns a SaveResult for a Flow
		// Custom Error containing a record-triggered String formula merge.
		if op == "insert" && len(args) == 2 && args[0].Kind == ValueObject && args[1].Kind == ValueBool && !allOrNone {
			if failure, ok := dml.FlowCapturedFormulaErrorResult(err); ok {
				return fieldKeyDMLResultsValue(op, args[0], []dml.Result{failure}), nil
			}
		}
		return Null, err
	}
	if allOrNone && hasDMLFailures(results) {
		vm.addVisualforceDMLPageMessages(results)
		// Explicit Database access-level overloads report denied record writes
		// with row details, while statements retain their own security boundary.
		if isDatabaseAccessLevelValue(accessLevel) && dmlMode == "SYSTEM_MODE" && externalIDField == "" {
			accessDenied := false
			for i := range results {
				if results[i].Success || results[i].Error != "insufficient access rights on record" && !isRunAsSharingDenialText(results[i].Error) {
					continue
				}
				switch op {
				case "update", "upsert":
					results[i].Error = "insufficient access rights on cross-reference id: " + apexIDTo18(string(results[i].ID))
					accessDenied = true
				case "undelete":
					results[i].StatusCode = "INSUFFICIENT_ACCESS_OR_READONLY"
					results[i].Error = "insufficient access rights on object id"
					accessDenied = true
				}
			}
			if accessDenied {
				return Null, rowDMLException(op, results, vm.dmlExceptionObjectTypes(args[0]))
			}
		}
		// Explicit SYSTEM_MODE list inserts use the statement-style envelope.
		// API 62/67 observations cover this three-argument overload.
		if op == "insert" && len(args) == 3 && args[0].Kind == ValueList && args[1].Kind == ValueBool && dmlMode == "SYSTEM_MODE" {
			return Null, statementDMLException(op, results, vm.dmlExceptionObjectTypes(args[0]))
		}
		// Captured Account, Contact and Opportunity required-field failures cover
		// Boolean and USER_MODE list inserts. Preserve uncaptured fields and APIs.
		version := vm.currentMethod.APIVersion
		if version == "" && vm.Org != nil {
			version = vm.Org.APIVersion
		}
		// Through API 57, explicit USER_MODE failures in saved tests, top-level
		// anonymous list inserts, Person Account inserts and overlapping future
		// updates keep the first failed row's message under SecurityException.
		// Saved Apex outside tests does the same for trigger addError rows.
		if ordinaryDatabaseCall && (!convertedDeleteIDs || op == "undelete") && isUserModeAccessLevel(accessLevel) && accessLevelPermissionSetID(accessLevel) == "" &&
			(apexversion.Range{Since: 50, Until: 58}).Allows(version) {
			liveFutureUpdate := vm.testContext == nil && vm.currentMethod.ClassName != "" && vm.currentMethod.APIVersion != "" &&
				vm.platformEventSubscriberRoute == platformEventSubscriber && vm.currentAsyncKind == "Future" &&
				op == "update" && len(args) == 2 && args[0].Kind == ValueObject
			objectTypes := vm.dmlExceptionObjectTypes(args[0])
			for index, item := range results {
				if item.Success || item.Error == "" {
					continue
				}
				if vm.testContext == nil && len(args) == 3 && args[1].Kind == ValueBool {
					if err := vm.legacyUserModeTriggerException(op, args[0], results, index); err != nil {
						return Null, err
					}
				}
				oversizedKey := op == "upsert" && externalIDField != "" && item.StatusCode == "FIELD_INTEGRITY_EXCEPTION" &&
					strings.HasPrefix(item.Error, "Specified External ID for ")
				if oversizedKey || vm.legacyAnonymousRecordTypeInsertFailure(op, item) ||
					(index < len(objectTypes) && vm.legacyUserModeRowFailure(op, args, objectTypes[index], item)) ||
					(liveFutureUpdate && item.StatusCode == "INVALID_ID_FIELD" && item.ID != "") {
					rows := legacyUserModeExceptionRows(op, results, item)
					return Null, legacyUserModeSecurityException(rowDMLException(op, rows, objectTypes), "System.SecurityException")
				}
				break
			}
		}
		if ordinaryDatabaseCall && apexversion.AtLeast(version, 62) && !apexversion.AtLeast(version, 68) && op == "insert" && args[0].Kind == ValueList && len(args) >= 2 && len(args) <= 3 && args[1].Kind == ValueBool && (len(args) == 2 || (isDatabaseAccessLevelValue(accessLevel) && dmlMode == "USER_MODE")) {
			objectTypes := vm.dmlExceptionObjectTypes(args[0])
			for index, item := range results {
				if item.Success || item.Error == "" {
					continue
				}
				details := dmlResultErrors(item)
				if item.StatusCode == "REQUIRED_FIELD_MISSING" && index < len(objectTypes) && len(details) > 0 && len(details[0].Fields) == 1 {
					object, field := objectTypes[index], details[0].Fields[0]
					if ((strings.EqualFold(object, "Account") || strings.EqualFold(object, "Opportunity")) && strings.EqualFold(field, "Name")) || (strings.EqualFold(object, "Contact") && strings.EqualFold(field, "LastName")) {
						return Null, rowDMLException(op, results, objectTypes)
					}
				}
				break
			}
		}
		// Native update_error_messages rows cover default/Boolean Database.update;
		// options, access levels and aliases retain their uncaptured local envelope.
		if op == "update" && (missingUpdateIDFailure(results) || (entry.updateRowEnvelope && firstFailureHasRecordID(results))) {
			return Null, rowDMLException(op, results, vm.dmlExceptionObjectTypes(args[0]))
		}
		if !ordinaryDatabaseCall {
			// Async and immediate aliases have no captured envelope.
			return Null, databaseDMLException(op, results, vm.dmlExceptionObjectTypes(args[0]))
		}
		return Null, statementDMLException(op, results, vm.dmlExceptionObjectTypes(args[0]))
	}
	// NATIVE api52_53_gates/org.tsv getid_fail rows (saved-class 52.0 and
	// 53.0): a FAILED update's SaveResult.getId() is null below B=53.0 and
	// the record Id from 53.0; a failed insert stays null at both (no Id
	// exists) and successes keep their Id at both (Apex Developer Guide
	// p.799, SaveResult/UpsertResult getId versioned statements).
	// The partial_dml_multifield captures retain the Id on explicit
	// USER_MODE field permission failures at APIs 50–52.
	if op == "update" {
		if major, known := apexversion.Major(vm.currentMethod.APIVersion); known && major < 53 {
			trimmed := append([]dml.Result(nil), results...)
			for i := range trimmed {
				// NATIVE partial_user_mode/org.tsv update_F_N istest 50.0: so do the
				// rows of an object that the user may not edit.
				fieldDenied := dmlOptions.ExplicitUserMode && (strings.HasPrefix(trimmed[i].Error, "Operation failed due to fields being inaccessible on Sobject ") ||
					i < len(refusals) && refusals[i].Error != "")
				// NATIVE refused_row_ids/org.tsv flowBefore_x istest 50.0 51.0: a row that
				// a flow refused before the save counts as failed too.
				if !trimmed[i].Success && trimmed[i].ID != "" && !fieldDenied {
					trimmed[i].ID = ""
				}
			}
			return fieldKeyDMLResultsValue(op, args[0], trimmed), nil
		}
	}
	value := fieldKeyDMLResultsValue(op, args[0], results)
	if vm.heapMaySample && op == "insert" && ordinaryDatabaseCall && !allOrNone && args[0].Kind == ValueList && vm.samplesSavedObjects() {
		vm.sampleLoad("Database.SaveResult")
	}
	// From API 53.0, a rejected Id-based upsert identifies the matched
	// active record. A failed insert or an unmatched Id has no result Id. A list
	// matched by key does the same (upsert_order keyRefused and storedOrder rows).
	if op == "upsert" && ordinaryDatabaseCall && (externalIDField == "" || strings.EqualFold(externalIDField, "Id") || args[0].Kind == ValueList) &&
		vm.Org != nil && hasDMLFailures(results) {
		current := apexversion.AtLeast(vm.currentMethod.APIVersion, 53)
		objectTypes := vm.dmlExceptionObjectTypes(args[0])
		rows := value.Coll.GetList()
		if value.Kind != ValueList {
			rows = []Value{value}
		}
		for i, result := range results {
			if result.Success || result.ID == "" || !current {
				continue
			}
			_, record, found := storage.LookupRecordByID(vm.Org.Objects[objectTypes[i]].Records, result.ID)
			if found && !record.System.IsDeleted {
				rows[i].Fields["id"] = databaseResultIDValue(result.ID)
			}
		}
	}
	return value, nil
}

func (vm *VM) executeDatabaseAsyncDML(op string, args []Value, result *Result) (Value, error) {
	if vm.rejectAsyncActions {
		return Null, vm.rejectSynchronousAsyncAction(fmt.Sprintf("Database.%sAsync cannot cross the synchronous LWC action boundary", op))
	}
	if len(args) == 0 || len(args) > 3 {
		return Null, fmt.Errorf("Database.%sAsync expects records, optional callback or AccessLevel", op)
	}
	callback := Null
	dmlArgs := []Value{args[0]}
	if len(args) >= 2 {
		if isDatabaseAllowCalloutsValue(args[1]) {
			return Null, unsupportedCallError("Database." + op + "Async AllowCallouts overload local async callout surface")
		}
		if isAsyncDMLCallbackCandidate(args[1]) {
			if err := vm.validateAsyncDMLCallbackValue(op, args[1]); err != nil {
				return Null, err
			}
			callback = args[1]
			if len(args) == 3 {
				if !isDatabaseAccessLevelValue(args[2]) {
					return Null, fmt.Errorf("Database.%sAsync callback overload expects AccessLevel", op)
				}
				dmlArgs = append(dmlArgs, args[2])
			}
		} else {
			dmlArgs = append(dmlArgs, args[1:]...)
		}
	}
	if value, handled, err := vm.versionedExternalInsert(op, args, result, true); handled {
		return value, err
	}
	if value, handled, err := vm.capturedAccountAsyncInsert(op, args, callback); handled {
		return value, err
	}
	value, err := vm.executeDatabaseDMLWithHistoryTestSeed(op, dmlArgs, result, false, false)
	if err != nil {
		return Null, err
	}
	if callback.Kind != ValueNull {
		if err := vm.invokeAsyncDMLCallback(op, callback, value, result); err != nil {
			return Null, err
		}
	}
	return value, nil
}

func isDatabaseAllowCalloutsValue(value Value) bool {
	return value.Kind == ValueObject && (strings.EqualFold(value.Type, "Database.AllowCallouts") || strings.EqualFold(value.Type, "AllowCallouts"))
}

func isAsyncDMLCallbackCandidate(value Value) bool {
	return value.Kind == ValueObject && !isDatabaseAccessLevelValue(value) && !isDatabaseDMLOptionsValue(value)
}

func (vm *VM) validateAsyncDMLCallbackValue(op string, value Value) error {
	callbackType := asyncDMLCallbackType(op)
	if strings.EqualFold(value.Type, callbackType) || vm.typeAssignableTo(value.Type, callbackType) {
		_, err := vm.asyncDMLCallbackMethod(op, value)
		return err
	}
	return fmt.Errorf("Database.%sAsync callback overload expects %s", op, callbackType)
}

func (vm *VM) asyncDMLCallbackMethod(op string, callback Value) (Method, error) {
	methodName := asyncDMLCallbackMethodName(op)
	arg := Object(asyncDMLCallbackResultType(op))
	method, ok, ambiguous := vm.resolveInstanceMethodForArgs(callback.Type, methodName, []Value{arg})
	if ambiguous {
		return Method{}, vm.ambiguousOverloadError(callback.Type+"."+methodName, []Value{arg})
	}
	if !ok {
		return Method{}, fmt.Errorf("async DML callback %s has no %s method", callback.Type, methodName)
	}
	return method, nil
}

func asyncDMLCallbackMethodName(op string) string {
	if op == "delete" {
		return "processDelete"
	}
	return "processSave"
}

func asyncDMLCallbackResultType(op string) string {
	if op == "delete" {
		return "Database.DeleteResult"
	}
	return "Database.SaveResult"
}

func asyncDMLCallbackType(op string) string {
	if op == "delete" {
		return "DataSource.AsyncDeleteCallback"
	}
	return "DataSource.AsyncSaveCallback"
}

func (vm *VM) invokeAsyncDMLCallback(op string, callback Value, value Value, result *Result) error {
	method, err := vm.asyncDMLCallbackMethod(op, callback)
	if err != nil {
		return err
	}
	values := []Value{value}
	if value.Kind == ValueList {
		values = value.Coll.GetList()
	}
	for _, item := range values {
		if _, err := vm.callMethodWithReceiver(method, callback, []Value{item}, result); err != nil {
			return err
		}
	}
	return nil
}

func isDatabaseAccessLevelValue(value Value) bool {
	return value.Kind == ValueObject && strings.EqualFold(value.Type, "AccessLevel")
}

func isUserModeAccessLevel(value Value) bool {
	return isDatabaseAccessLevelValue(value) && strings.EqualFold(strings.TrimSpace(value.Text), "USER_MODE")
}

func databaseAccessLevelSecurityMode(value Value) string {
	if !isDatabaseAccessLevelValue(value) {
		return ""
	}
	mode := strings.ToUpper(strings.TrimSpace(value.Text))
	switch mode {
	case "USER_MODE", "SYSTEM_MODE":
		return mode
	default:
		return ""
	}
}

func isDatabaseDMLOptionsValue(value Value) bool {
	return value.Kind == ValueObject && (strings.EqualFold(value.Type, "Database.DMLOptions") || strings.EqualFold(value.Type, "DMLOptions"))
}

func apexMemberKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func databaseAsyncLocatorValue(value Value) Value {
	if locator, known := value.Fields[databaseAsyncLocatorField]; known {
		return locator
	}
	switch value.Kind {
	case ValueString:
		return value
	case ValueObject:
		if value.Type == "Database.QueryLocator" || value.Type == "Database.Cursor" || value.Type == "Database.PaginationCursor" {
			if query, ok := value.Fields["Query"]; ok && query.Kind == ValueString && query.Text != "" {
				return String("local-query:" + query.Text)
			}
			return String("local-query")
		}
		if id, ok := value.Fields["id"]; ok && id.Kind != ValueNull {
			return String("local-result:" + id.String())
		}
		return String("local-result:" + strings.ToLower(value.Type))
	case ValueList:
		return String(fmt.Sprintf("local-list:%d", len(value.Coll.GetList())))
	default:
		return String("local-result")
	}
}

func newDatabaseDMLOptions() Value {
	options := Object("Database.DMLOptions")
	options.Fields["allowFieldTruncation"] = Null
	options.Fields["AllowFieldTruncation"] = options.Fields["allowFieldTruncation"]
	options.Fields["assignmentRuleHeader"] = newDatabaseHeaderObject("Database.AssignmentRuleHeader")
	options.Fields["AssignmentRuleHeader"] = options.Fields["assignmentRuleHeader"]
	options.Fields["duplicateRuleHeader"] = newDatabaseHeaderObject("Database.DuplicateRuleHeader")
	options.Fields["DuplicateRuleHeader"] = options.Fields["duplicateRuleHeader"]
	options.Fields["emailHeader"] = newDatabaseHeaderObject("Database.EmailHeader")
	options.Fields["EmailHeader"] = options.Fields["emailHeader"]
	options.Fields["localeOptions"] = Null
	options.Fields["LocaleOptions"] = Null
	options.Fields["localizeErrors"] = Null
	options.Fields["LocalizeErrors"] = options.Fields["localizeErrors"]
	options.Fields["optAllOrNone"] = Null
	options.Fields["OptAllOrNone"] = Null
	return options
}

func newDatabaseHeaderObject(typeName string) Value {
	header := Object(typeName)
	switch typeName {
	case "Database.AssignmentRuleHeader":
		header.Fields["AssignmentRuleId"] = Null
		header.Fields["UseDefaultRule"] = Null
	case "Database.DuplicateRuleHeader":
		header.Fields["AllowSave"] = Null
		header.Fields["RunAsCurrentUser"] = Null
	case "Database.EmailHeader":
		header.Fields["TriggerAutoResponseEmail"] = Null
		header.Fields["TriggerOtherEmail"] = Null
		header.Fields["TriggerUserEmail"] = Null
	}
	return header
}

func cloneDatabaseOptionsObject(value Value) Value {
	clone := value
	if value.Fields == nil {
		return clone
	}
	clone.Fields = make(map[string]Value, len(value.Fields))
	for field, fieldValue := range value.Fields {
		clone.Fields[field] = fieldValue
	}
	return clone
}

func databaseDMLOptionsAllOrNone(value Value, fallback bool) bool {
	found := false
	for _, field := range []string{"optAllOrNone", "OptAllOrNone"} {
		if option, ok := value.Fields[field]; ok && option.Kind == ValueBool {
			found = true
			if !option.Bool {
				return false
			}
		}
	}
	if found {
		return true
	}
	return fallback
}

// Explicit Database.insert/update Task overloads support assignment email capture.
func (vm *VM) databaseDMLOptionsForRecords(op string, records, value Value, ordinaryDatabaseCall bool) (dml.Options, error) {
	if err := vm.validateAssignmentRuleOptionRoute(op, records, value); err != nil {
		return dml.Options{}, err
	}
	if !databaseDMLOptionConfigured(value, "EmailHeader", true) {
		return databaseDMLOptions(value)
	}
	if op != "insert" && op != "update" {
		return dml.Options{}, unsupportedCallError("Database.DMLOptions.EmailHeader local DML option behavior")
	}
	if op == "insert" {
		if options, ok, err := vm.caseLeadEmailHeaderInsert(records, value); ok || err != nil {
			return options, err
		}
	}
	if op == "insert" && (vm.accountEmailHeaderInsert(records, value) ||
		(ordinaryDatabaseCall && vm.userEmailHeaderInsert(records, value))) {
		return databaseDMLOptionsWithoutEmailHeader(value)
	}
	return vm.taskEmailDMLOptions(records, value, true)
}

// Salesforce accepts these flags for Account insertion without an email action.
func (vm *VM) accountEmailHeaderInsert(records, options Value) bool {
	items := []Value{records}
	if records.Kind == ValueList {
		items = records.Coll.GetList()
	}
	if len(items) == 0 {
		return false
	}
	for _, item := range items {
		if item.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(item), "Account") {
			return false
		}
	}
	for key, header := range options.Fields {
		if !strings.EqualFold(key, "EmailHeader") || header.Kind == ValueNull {
			continue
		}
		if header.Kind != ValueObject {
			return false
		}
		for name, setting := range header.Fields {
			if setting.Kind == ValueNull {
				continue
			}
			if setting.Kind != ValueBool || (!strings.EqualFold(name, "TriggerUserEmail") && !strings.EqualFold(name, "TriggerOtherEmail") && !strings.EqualFold(name, "TriggerAutoResponseEmail")) {
				return false
			}
		}
	}
	return true
}

// The native User list insert accepts both email switches set to false, with
// or without the false auto-response flag.
func (vm *VM) userEmailHeaderInsert(records, options Value) bool {
	element, _ := collectionElementType(records.Type)
	if records.Kind != ValueList || !strings.EqualFold(element, "User") || len(records.Coll.GetList()) == 0 {
		return false
	}
	for _, item := range records.Coll.GetList() {
		if !vm.isEmailSuppressionUser(item) {
			return false
		}
	}
	return userEmailHeaderSuppressed(options)
}

func (vm *VM) isEmailSuppressionUser(item Value) bool {
	return item.Kind == ValueObject && !item.classInstance && strings.EqualFold(vm.canonicalSObjectValueType(item), "User")
}

func userEmailHeaderSuppressed(options Value) bool {
	var userEmail, otherEmail bool
	for key, header := range options.Fields {
		if !strings.EqualFold(key, "EmailHeader") || header.Kind == ValueNull {
			continue
		}
		if header.Kind != ValueObject {
			return false
		}
		for name, setting := range header.Fields {
			if setting.Kind == ValueNull {
				continue
			}
			if setting.Kind != ValueBool || setting.Bool {
				return false
			}
			switch strings.ToLower(name) {
			case "triggeruseremail":
				userEmail = true
			case "triggerotheremail":
				otherEmail = true
			case "triggerautoresponseemail":
			default:
				return false
			}
		}
	}
	return userEmail && otherEmail
}

// The same header validation serves explicit overloads and per-record options.
// Per-record false is proved for Task insert/upsert; enabling notifications there
// requires a separate contract and must not silently discard a request.
func (vm *VM) taskEmailDMLOptions(records, value Value, allowEnabled bool) (dml.Options, error) {
	unsupported := func() (dml.Options, error) {
		return dml.Options{}, unsupportedCallError("Database.DMLOptions.EmailHeader local DML option behavior")
	}
	items := []Value{records}
	if records.Kind == ValueList {
		items = records.Coll.GetList()
	}
	if len(items) == 0 {
		return unsupported()
	}
	for _, item := range items {
		if item.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(item), "Task") {
			return unsupported()
		}
	}
	configured, enabled := false, false
	for key, header := range value.Fields {
		if !strings.EqualFold(key, "EmailHeader") || header.Kind == ValueNull {
			continue
		}
		if header.Kind != ValueObject {
			return unsupported()
		}
		for flag, setting := range header.Fields {
			if setting.Kind == ValueNull {
				continue
			}
			if !strings.EqualFold(flag, "TriggerUserEmail") || setting.Kind != ValueBool {
				return unsupported()
			}
			if configured && enabled != setting.Bool {
				return unsupported()
			}
			configured, enabled = true, setting.Bool
		}
	}
	if enabled && !allowEnabled {
		return unsupported()
	}
	clean := cloneDatabaseOptionsObject(value)
	for key := range clean.Fields {
		if strings.EqualFold(key, "EmailHeader") {
			clean.Fields[key] = Null
		}
	}
	options, err := databaseDMLOptions(clean)
	if err != nil {
		return options, err
	}
	options.CaptureTaskAssignmentEmail = configured && enabled
	return options, nil
}

func databaseDMLOptions(value Value) (dml.Options, error) {
	// DuplicateRuleHeader.allowSave applies to explicit options (native DR04).
	for _, field := range []struct {
		name       string
		inspectMap bool
	}{
		{name: "EmailHeader", inspectMap: true},
		{name: "LocaleOptions"},
		{name: "LocalizeErrors"},
	} {
		if databaseDMLOptionConfigured(value, field.name, field.inspectMap) {
			return dml.Options{}, unsupportedCallError("Database.DMLOptions." + field.name + " local DML option behavior")
		}
	}
	assignment, err := databaseAssignmentRuleOptions(value)
	if err != nil {
		return dml.Options{}, err
	}
	options := dml.Options{AssignmentRule: assignment, AllowDuplicateSave: databaseDuplicateRuleHeaderAllowSave(value)}
	for _, field := range []string{"allowFieldTruncation", "AllowFieldTruncation"} {
		if option, ok := value.Fields[field]; ok && option.Kind == ValueBool && option.Bool {
			options.AllowFieldTruncation = true
			break
		}
	}
	return options, nil
}

func databaseDMLOptionConfigured(value Value, fieldName string, inspectMap bool) bool {
	for field, option := range value.Fields {
		if !strings.EqualFold(field, fieldName) || option.Kind == ValueNull {
			continue
		}
		if strings.EqualFold(fieldName, "LocalizeErrors") && option.Kind == ValueBool && !option.Bool {
			continue
		}
		if !inspectMap || option.Kind != ValueObject {
			return true
		}
		for _, nested := range option.Fields {
			if nested.Kind != ValueNull {
				return true
			}
		}
	}
	return false
}

func (vm *VM) applyPerRecordDMLTargetOptions(op string, records []storage.Record, targets []*Value) error {
	if vm == nil || vm.Org == nil || len(records) == 0 || len(targets) == 0 {
		return nil
	}
	for i := range records {
		if i >= len(targets) || targets[i] == nil || targets[i].Kind != ValueObject {
			continue
		}
		value, ok := targets[i].Fields[sobjectDMLOptionsField]
		if !ok || !isDatabaseDMLOptionsValue(value) {
			continue
		}
		if err := vm.validateAssignmentRuleOptionRoute(op, *targets[i], value); err != nil {
			return err
		}
		var options dml.Options
		var err error
		if (op == "insert" || op == "upsert") && databaseDMLOptionConfigured(value, "EmailHeader", true) {
			accepted := false
			if op == "insert" {
				options, accepted, err = vm.perRecordEmailOptions(*targets[i], value)
			}
			if !accepted && err == nil {
				options, err = vm.taskEmailDMLOptions(*targets[i], value, false)
			}
		} else {
			options, err = databaseDMLOptions(value)
		}
		if err != nil {
			return err
		}
		records[i].AssignmentRule = options.AssignmentRule
		if !options.AllowFieldTruncation {
			continue
		}
		vm.applyRecordFieldTruncation(&records[i])
	}
	return nil
}

func (vm *VM) applyRecordFieldTruncation(record *storage.Record) {
	if vm == nil || vm.Org == nil || record == nil {
		return
	}
	state, ok := vm.objectState(record.Object)
	if !ok {
		return
	}
	definition := state.Definition
	for fieldName, value := range record.Fields {
		if value.Kind != storage.ValueString {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, fieldName)
		if !ok {
			continue
		}
		// The limit that the engine refuses by is the one that truncates.
		field := dml.CapturedTextLength(definition.APIName, canonical, definition.Fields[canonical], !vm.newRefusals())
		// setOptions truncation uses the same textarea limit as
		// explicit Database options, without normalizing embedded newlines.
		textArea := field.Type == storage.FieldString && strings.EqualFold(strings.TrimSpace(field.DisplayType), "TEXTAREA")
		if field.Length <= 0 || (!vmSingleLineTextField(field) && !textArea) {
			continue
		}
		if cut, long := dml.TruncatedTextValue(field, value); long {
			record.Fields[fieldName] = cut
		}
	}
}

func vmSingleLineTextField(field storage.Field) bool {
	if field.Type != storage.FieldString && field.Type != storage.FieldPicklist {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "TEXTAREA", "LONGTEXTAREA", "RICHTEXTAREA":
		return false
	default:
		return true
	}
}

// syncDatabaseOptionAliasField keeps the other casing of a DMLOptions field in
// step. The alias is a field of its own, so its write is priced like any other.
func (vm *VM) syncDatabaseOptionAliasField(value *Value, field string, fieldValue Value) {
	if value == nil || value.Kind != ValueObject || value.Fields == nil {
		return
	}
	var aliases []string
	switch value.Type {
	case "Database.DMLOptions", "DMLOptions":
		switch strings.ToLower(field) {
		case "localeoptions":
			aliases = []string{"localeOptions", "LocaleOptions"}
		case "allowfieldtruncation":
			aliases = []string{"allowFieldTruncation", "AllowFieldTruncation"}
		case "localizeerrors":
			aliases = []string{"localizeErrors", "LocalizeErrors"}
		case "optallornone":
			aliases = []string{"optAllOrNone", "OptAllOrNone"}
		}
	}
	for _, alias := range aliases {
		if alias == field {
			continue
		}
		vm.heapFieldChange(*value, alias, fieldValue)
		value.Fields[alias] = fieldValue
	}
}

func (vm *VM) deleteIDsToSObjects(value Value) (Value, bool) {
	switch value.Kind {
	case ValueString:
		record, ok := vm.deleteIDToSObject(value.Text)
		return record, ok
	case ValueObject:
		if strings.EqualFold(value.Type, "Id") {
			id, err := platformScalarText(value, "Id")
			if err != nil {
				return value, false
			}
			record, ok := vm.deleteIDToSObject(id)
			return record, ok
		}
	case ValueList:
		if len(value.Coll.GetList()) == 0 {
			return value, false
		}
		out := List()
		out.Type = "List<sObject>"
		for _, item := range value.Coll.GetList() {
			record, ok := vm.deleteIDsToSObjects(item)
			if !ok || record.Kind != ValueObject {
				return value, false
			}
			out.SetList(append(out.Coll.GetList(), record))
		}
		return out, true
	}
	return value, false
}

func (vm *VM) deleteIDToSObject(id string) (Value, bool) {
	if len(id) < 3 {
		return Null, false
	}
	objectName, ok := vm.sObjectNameForIDPrefix(id[:3])
	if !ok {
		objectName, ok = vm.sObjectNameForExistingID(id)
	}
	if ok {
		record := Object(objectName)
		record.Fields["Id"] = platformScalar("Id", id)
		return record, true
	}
	return Null, false
}

func (vm *VM) sObjectNameForExistingID(id string) (string, bool) {
	if vm == nil || vm.Org == nil {
		return "", false
	}
	wanted := storage.ID(id)
	names := make([]string, 0, len(vm.Org.Objects))
	for name, object := range vm.Org.Objects {
		if _, ok := object.Records[wanted]; ok {
			names = append(names, name)
			continue
		}
		for candidateID := range object.Records {
			if apexIDTextEqual(string(candidateID), id) {
				names = append(names, name)
				break
			}
		}
	}
	if len(names) != 1 {
		return "", false
	}
	return names[0], true
}

func (vm *VM) executeDatabaseRecordAction(op string, args []Value, result *Result, resultType string) (Value, error) {
	if len(args) == 0 || len(args) > 2 {
		return Null, fmt.Errorf("Database.%s expects records and optional allOrNone", op)
	}
	// emptyRecycleBin returns per-record failures when allOrNone is omitted.
	allOrNone := op != "emptyRecycleBin"
	if len(args) == 2 {
		if args[1].Kind != ValueBool {
			return Null, fmt.Errorf("Database.%s allOrNone expects Boolean", op)
		}
		allOrNone = args[1].Bool
	}
	if op == "emptyRecycleBin" || op == "lock" || op == "unlock" {
		records, ok := vm.deleteIDsToSObjects(args[0])
		if ok {
			args[0] = records
		}
	}
	results, err := vm.applyDatabaseRecordAction(op, args[0], allOrNone, result)
	if err != nil {
		return Null, err
	}
	if allOrNone && hasDMLFailures(results) {
		return Null, databaseDMLException(op, results, vm.dmlExceptionObjectTypes(args[0]))
	}
	values := make([]Value, 0, len(results))
	for _, dmlResult := range results {
		row := Object(resultType)
		row.Fields["success"] = Bool(dmlResult.Success)
		row.Fields["id"] = databaseResultIDValue(dmlResult.ID)
		row.Fields["error"] = String(dmlResult.Error)
		row.Fields["errors"] = databaseErrorsList(dmlResult, resultType)
		values = append(values, row)
	}
	if args[0].Kind == ValueList {
		return List(values...), nil
	}
	if len(values) == 0 {
		return Null, nil
	}
	return values[0], nil
}

func (vm *VM) executeDatabaseTreeSave(args []Value, result *Result) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("Database.treeSave expects sObject or List<SObject>")
	}
	if vm.Org == nil {
		return Null, fmt.Errorf("DML requires org state")
	}
	listInput := args[0].Kind == ValueList
	roots := []Value{args[0]}
	if listInput {
		roots = args[0].Coll.GetList()
	}
	point := vm.beginDMLRollbackPoint(true, false)
	defer vm.finishDMLRollbackPoint(point)
	values := make([]Value, 0, len(roots))
	for i := range roots {
		value, err := vm.treeSaveOne(roots[i], result)
		if err != nil {
			if undoErr := vm.restoreSaveAttempt(point); undoErr != nil {
				return Null, undoErr
			}
			return Null, err
		}
		values = append(values, value)
		if !databaseNestedSaveSuccess(value) {
			if undoErr := vm.restoreSaveAttempt(point); undoErr != nil {
				return Null, undoErr
			}
			if listInput {
				return List(values...), nil
			}
			return value, nil
		}
	}
	if listInput {
		return List(values...), nil
	}
	if len(values) == 0 {
		return Null, nil
	}
	return values[0], nil
}

func (vm *VM) treeSaveOne(root Value, result *Result) (Value, error) {
	if root.Kind != ValueObject {
		return Null, fmt.Errorf("Database.treeSave expects sObject values")
	}
	children, err := vm.treeSaveChildGroups(root)
	if err != nil {
		return Null, err
	}
	parentOperation := "insert"
	if id := sObjectIDFromFields(root.Fields); id != "" {
		parentOperation = "update"
	}
	parentResults, err := vm.applyDML(parentOperation, root, true, "", dml.Options{}, result)
	if err != nil {
		return Null, err
	}
	parent := databaseNestedSaveResult(parentResults, nil)
	if hasDMLFailures(parentResults) {
		return parent, nil
	}
	parentID := parentResults[0].ID
	relationshipResults := List()
	for _, group := range children {
		childResults := make([]dml.Result, 0, len(group.children))
		for _, child := range group.children {
			if err := vm.ensureTreeSaveLeaf(child); err != nil {
				return Null, err
			}
			if _, _, ok := objectFieldValue(child, group.lookupField); !ok {
				vm.setExplicitSObjectFieldValue(&child, group.lookupField, platformScalar("Id", string(parentID)))
			}
			childOperation := "insert"
			if id := sObjectIDFromFields(child.Fields); id != "" {
				childOperation = "update"
			}
			results, err := vm.applyDML(childOperation, child, true, "", dml.Options{}, result)
			if err != nil {
				return Null, err
			}
			childResults = append(childResults, results...)
		}
		relationship := Object("Database.RelationshipSaveResult")
		relationship.Fields["relationshipName"] = String(group.relationshipName)
		relationship.Fields["saveResults"] = List(databaseNestedSaveResults(childResults, nil)...)
		relationshipResults.SetList(append(relationshipResults.Coll.GetList(), relationship))
		if hasDMLFailures(childResults) {
			parent.Fields["success"] = Bool(false)
		}
	}
	parent.Fields["relationshipSaveResults"] = relationshipResults
	return parent, nil
}

type treeSaveChildGroup struct {
	relationshipName string
	childObject      string
	lookupField      string
	children         []Value
}

func (vm *VM) treeSaveChildGroups(root Value) ([]treeSaveChildGroup, error) {
	if vm.Org == nil {
		return nil, fmt.Errorf("DML requires org state")
	}
	parentObject, ok := vm.resolveObjectName(root.Type)
	if !ok {
		return nil, fmt.Errorf("Database.treeSave unknown object %s", root.Type)
	}
	groups := make([]treeSaveChildGroup, 0)
	for field, value := range root.Fields {
		if isInternalSObjectField(field) || value.Kind != ValueList {
			continue
		}
		childObject, lookupField, relationshipName, ok, err := vm.treeSaveChildRelationship(parentObject, field)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		children := make([]Value, 0, len(value.Coll.GetList()))
		for _, child := range value.Coll.GetList() {
			if child.Kind != ValueObject {
				return nil, fmt.Errorf("Database.treeSave relationship %s expects sObject children", relationshipName)
			}
			if !strings.EqualFold(child.Type, childObject) {
				return nil, fmt.Errorf("Database.treeSave relationship %s expects %s children", relationshipName, childObject)
			}
			children = append(children, child)
		}
		groups = append(groups, treeSaveChildGroup{
			relationshipName: relationshipName,
			childObject:      childObject,
			lookupField:      lookupField,
			children:         children,
		})
	}
	return groups, nil
}

func (vm *VM) treeSaveChildRelationship(parentObject, relationshipName string) (string, string, string, bool, error) {
	var childObject, lookupField, canonicalRelationship string
	for name, state := range vm.Org.Objects {
		for _, relation := range state.Definition.Relations {
			if !relationshipTargetsObject(relation, parentObject) || relation.Polymorphic || strings.TrimSpace(relation.Field) == "" {
				continue
			}
			childRelationship := relation.ChildRelationship
			if childRelationship == "" {
				childRelationship = derivedVMChildRelationshipName(state.Definition, relation.Field, !vm.newRefusals())
			}
			if !vmRelationshipNameMatches(vm.relationshipNamespace(relationshipName), childRelationship, relationshipName) {
				continue
			}
			if childObject != "" {
				return "", "", "", false, unsupportedCallError("Database.treeSave ambiguous child relationship " + relationshipName)
			}
			childObject = name
			lookupField = relation.Field
			canonicalRelationship = childRelationship
		}
	}
	if childObject == "" {
		return "", "", "", false, nil
	}
	return childObject, lookupField, canonicalRelationship, true, nil
}

func (vm *VM) ensureTreeSaveLeaf(value Value) error {
	if value.Kind != ValueObject {
		return fmt.Errorf("Database.treeSave expects sObject children")
	}
	if vm.Org == nil {
		return fmt.Errorf("DML requires org state")
	}
	objectName, ok := vm.resolveObjectName(value.Type)
	if !ok {
		return fmt.Errorf("Database.treeSave unknown object %s", value.Type)
	}
	definition := vm.Org.Objects[objectName].Definition
	for field, child := range value.Fields {
		if child.Kind == ValueList && vm.isChildRelationshipField(definition, field) {
			return unsupportedCallError("Database.treeSave nested child relationship local tree surface")
		}
	}
	return nil
}

func databaseNestedSaveResults(results []dml.Result, relationships []Value) []Value {
	values := make([]Value, 0, len(results))
	for _, result := range results {
		values = append(values, databaseNestedSaveResult([]dml.Result{result}, relationships))
	}
	return values
}

func databaseNestedSaveResult(results []dml.Result, relationships []Value) Value {
	row := Object("Database.NestedSaveResult")
	if len(results) == 0 {
		row.Fields["success"] = Bool(false)
		row.Fields["id"] = Null
		row.Fields["errors"] = List()
	} else {
		row.Fields["success"] = Bool(results[0].Success)
		row.Fields["id"] = databaseResultIDValue(results[0].ID)
		row.Fields["error"] = String(results[0].Error)
		row.Fields["errors"] = databaseErrorsList(results[0], "Database.NestedSaveResult")
	}
	row.Fields["relationshipSaveResults"] = List(relationships...)
	return row
}

func databaseNestedSaveSuccess(value Value) bool {
	if value.Kind != ValueObject {
		return false
	}
	success, ok := value.Fields["success"]
	if !ok || success.Kind != ValueBool || !success.Bool {
		return false
	}
	relationships, ok := value.Fields["relationshipSaveResults"]
	if !ok || relationships.Kind != ValueList {
		return true
	}
	for _, relationship := range relationships.Coll.GetList() {
		if relationship.Kind != ValueObject {
			return false
		}
		saveResults, ok := relationship.Fields["saveResults"]
		if !ok || saveResults.Kind != ValueList {
			continue
		}
		for _, child := range saveResults.Coll.GetList() {
			if !databaseNestedSaveSuccess(child) {
				return false
			}
		}
	}
	return true
}

func (vm *VM) executeDatabaseConvertLead(args []Value, result *Result) (Value, error) {
	if len(args) == 0 || len(args) > 3 {
		return Null, fmt.Errorf("Database.convertLead expects LeadConvert or List<LeadConvert>")
	}
	if vm.Org == nil {
		return Null, fmt.Errorf("DML requires org state")
	}
	allOrNone := true
	for _, arg := range args[1:] {
		if arg.Kind == ValueBool {
			allOrNone = arg.Bool
			continue
		}
		if isDatabaseAccessLevelValue(arg) || isDatabaseDMLOptionsValue(arg) {
			continue
		}
		return Null, unsupportedCallError("Database.convertLead overload option local lead conversion surface")
	}
	listInput := args[0].Kind == ValueList
	converts := []Value{args[0]}
	if listInput {
		converts = args[0].Coll.GetList()
	}
	// NATIVE conversion_and_controller_results/org.tsv:154-185.
	// A partial request owns each conversion separately. An atomic
	// request also owns every successful conversion until the end.
	group := vm.beginDMLRollbackPoint(allOrNone, false)
	defer vm.finishDMLRollbackPoint(group)
	values := make([]Value, 0, len(converts))
	for slot, convert := range converts {
		point := vm.beginDMLRollbackPoint(!allOrNone, false)
		row, err := vm.convertLeadOne(convert, result)
		if err == nil && databaseLeadConvertSuccess(row) {
			vm.finishDMLRollbackPoint(point)
		} else {
			if allOrNone {
				point = group
			}
			if undoErr := vm.restoreSaveAttempt(point); undoErr != nil {
				return Null, undoErr
			}
		}
		if err != nil {
			if allOrNone {
				var thrown *apexThrowError
				if errors.As(err, &thrown) {
					if details, ok := thrown.value.Fields["__dmlErrors"]; ok && details.Kind == ValueList {
						for _, detail := range details.Coll.GetList() {
							detail.Fields["index"] = Int(int64(slot))
						}
					}
				}
				return Null, err
			}
			leadID := ""
			if id, ok := databaseLeadConvertField(convert, "leadId"); ok && isApexIDLikeValue(id) {
				leadID = scalarText(id)
			}
			failure := databaseLeadConvertFailure(leadID, err.Error())
			var thrown *apexThrowError
			if errors.As(err, &thrown) {
				if details, ok := thrown.value.Fields["__dmlErrors"]; ok && details.Kind == ValueList {
					failure.Fields["errors"] = details
				}
			}
			values = append(values, failure)
			continue
		}
		values = append(values, row)
		if allOrNone && !databaseLeadConvertSuccess(row) {
			break
		}
	}
	if listInput {
		return List(values...), nil
	}
	if len(values) == 0 {
		return Null, nil
	}
	return values[0], nil
}

func storageRecordStringField(record storage.Record, field string) string {
	value, ok := record.GetField(field)
	if !ok {
		return ""
	}
	switch value.Kind {
	case storage.ValueString:
		return value.String
	case storage.ValueID:
		return string(value.ID)
	default:
		return ""
	}
}

func (vm *VM) executeApprovalIsLocked(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("Approval.isLocked expects record or Id")
	}
	value := args[0]
	if records, ok := vm.deleteIDsToSObjects(value); ok {
		value = records
	}
	if value.Kind == ValueList {
		out := typedMap("Map<Id,Boolean>")
		for _, item := range value.Coll.GetList() {
			record, err := vm.recordFromValue(&item)
			if err != nil {
				return Null, err
			}
			key := databaseResultIDValue(record.ID)
			encodedKey := vm.mapKey(key)
			out.Coll.GetMap()[encodedKey] = Bool(vm.isRecordLocked(record.ID))
			out.Coll.GetMapKeys()[encodedKey] = key
		}
		return out, nil
	}
	record, err := vm.recordFromValue(&value)
	if err != nil {
		return Null, err
	}
	return Bool(vm.isRecordLocked(record.ID)), nil
}

func databaseCursorNumRecords(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	if unresolvedCursorJSON(receiver) {
		return Null, receiver, false, true, unsupportedCallError("Database.Cursor JSON queryId resolution outside the local execution")
	}
	if len(args) != 0 {
		return Null, receiver, false, true, fmt.Errorf("%s.%s expects 0 arguments", receiver.Type, method)
	}
	if receiver.Fields["__recordAccessCountFault"].Bool {
		return Null, receiver, false, true, &RuntimeError{
			Type: "System.UnexpectedException", Message: salesforceSystemErrorMessage(-1004578378),
			PlatformFault: true, reportPlatformFaultType: true,
		}
	}
	records, ok := receiver.Fields["Records"]
	if !ok || records.Kind != ValueList {
		return Int(0), receiver, false, true, nil
	}
	return Int(int64(len(records.Coll.GetList()))), receiver, false, true, nil
}

func (vm *VM) databaseCursorFetch(receiver Value, method string, args []Value, deleted bool) (Value, Value, bool, bool, error) {
	if unresolvedCursorJSON(receiver) {
		return Null, receiver, false, true, unsupportedCallError("Database.Cursor JSON queryId resolution outside the local execution")
	}
	if strings.EqualFold(receiver.Type, "Database.Cursor") && len(args) == 2 && (args[0].Kind == ValueNull || args[1].Kind == ValueNull) {
		return Null, receiver, false, true, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
	}
	if len(args) != 2 || args[0].Kind != ValueInt || args[1].Kind != ValueInt {
		return Null, receiver, false, true, fmt.Errorf("%s.%s expects start and page size Integers", receiver.Type, method)
	}
	records, ok := receiver.Fields["Records"]
	if !ok || records.Kind != ValueList {
		records = List()
	}
	start := int(args[0].Int)
	size := int(args[1].Int)
	if strings.EqualFold(receiver.Type, "Database.Cursor") {
		// R065-R120: null checks precede the negative checks; Integer addition
		// wraps before the bound check, including the MAX_VALUE controls.
		if start < 0 {
			return Null, receiver, false, true, newExceptionError("InvalidParameterValueException", fmt.Sprintf("Start position cannot be a negative value: %d", start))
		}
		if size < 0 {
			return Null, receiver, false, true, newExceptionError("InvalidParameterValueException", fmt.Sprintf("Fetch size cannot be a negative value: %d", size))
		}
		bound := int(int32(start) + int32(size))
		if bound > len(records.Coll.GetList()) {
			return Null, receiver, false, true, newExceptionError("InvalidParameterValueException", fmt.Sprintf("Fetch beyond bound detected: %d", bound))
		}
		if _, _, other := vm.handleOfAnotherUser(receiver); other && vm.newRefusals() {
			return Null, receiver, false, true, newExceptionError("System.FatalCursorException", "Only the user who executed the original query can access additional results.")
		}
		var snapshots []Value
		if bound >= start {
			snapshots = records.Coll.GetList()[start:bound]
		}
		page, err := vm.databaseQueryHandlePage(receiver, snapshots)
		if err != nil {
			return Null, receiver, false, true, err
		}
		if err := vm.incrementLimit("fetchCallsOnApexCursor", 1); err != nil {
			return Null, receiver, false, true, err
		}
		if err := vm.incrementLimit("queries", 1); err != nil {
			return Null, receiver, false, true, err
		}
		if err := vm.incrementLimit("queryRows", len(page.Coll.GetList())); err != nil {
			return Null, receiver, false, true, err
		}
		if vm.heapMaySample && vm.samplesSavedObjects() && vm.testExecutionEntry.heapLibraries["Database.Cursor"] {
			vm.sampleLoad("Database.Cursor.fetch")
		}
		return page, receiver, false, true, nil
	}
	if start < 0 {
		start = 0
	}
	if size < 0 {
		size = 0
	}
	if (strings.EqualFold(receiver.Type, "Database.Cursor") || strings.EqualFold(receiver.Type, "Database.PaginationCursor")) && size > 0 && start+size > len(records.Coll.GetList()) {
		return Null, receiver, false, true, newExceptionError("System.InvalidParameterValueException", fmt.Sprintf("Fetch beyond bound detected: %d", start+size))
	}
	if start > len(records.Coll.GetList()) {
		start = len(records.Coll.GetList())
	}
	end := start + size
	if end > len(records.Coll.GetList()) {
		end = len(records.Coll.GetList())
	}
	var rows []Value
	deletedRecords := 0
	if strings.EqualFold(receiver.Type, "Database.PaginationCursor") && size > 0 {
		// Native rows (pagination_cursor_fetch/org.tsv postCreationDelete,
		// saved-class @IsTest runs at APIs 66.0/67.0): a row deleted after
		// cursor creation is skipped, counted in numDeletedRecords, and the
		// next index advances past it. The baseline walk also counts deleted
		// rows immediately following a full page, a shape without native rows.
		// The standard Database.Cursor path re-executes by
		// creation-time IDs instead (databaseQueryHandlePage) and has no
		// captured delete behavior, so it keeps its own route.
		live := make([]Value, 0, size)
		walkEnd := start
		var aliases paginationCursorRecordAliases
		for pos := start; pos < len(records.Coll.GetList()); pos++ {
			if vm.paginationCursorRowDeleted(records.Coll.GetList()[pos], &aliases) {
				deletedRecords++
				walkEnd = pos + 1
				continue
			}
			if len(live) >= size {
				break
			}
			live = append(live, records.Coll.GetList()[pos])
			walkEnd = pos + 1
		}
		rows = live
		end = walkEnd
	} else {
		rows = append([]Value(nil), records.Coll.GetList()[start:end]...)
	}
	page := List(rows...)
	page.Type = "List<SObject>"
	if deleted {
		return Int(0), receiver, false, true, nil
	}
	if strings.EqualFold(receiver.Type, "Database.PaginationCursor") {
		// Native rows (pagination_cursor_fetch/org.tsv, saved-class @IsTest
		// runs at APIs 66.0/67.0): each successful fetchPage charges one SOQL
		// query and the fetched rows against the SOQL row limit, and no
		// pagination counter; the pagination rows were charged at creation by
		// scope. The shared fetch-call counter is untouched here; no native
		// row covers that counter for fetchPage.
		if err := vm.incrementLimit("queries", 1); err != nil {
			return Null, receiver, false, true, err
		}
		if err := vm.incrementLimit("queryRows", len(page.Coll.GetList())); err != nil {
			return Null, receiver, false, true, err
		}
	}
	if strings.EqualFold(receiver.Type, "Database.Cursor") {
		if err := vm.incrementLimit("fetchCallsOnApexCursor", 1); err != nil {
			return Null, receiver, false, true, err
		}
		if err := vm.incrementLimit("queries", 1); err != nil {
			return Null, receiver, false, true, err
		}
		if err := vm.incrementLimit("queryRows", len(page.Coll.GetList())); err != nil {
			return Null, receiver, false, true, err
		}
		return page, receiver, false, true, nil
	}
	out := Object("Database.CursorFetchResult")
	out.Fields["records"] = page
	nextIndex := end
	if end >= len(records.Coll.GetList()) {
		nextIndex = 0
	}
	out.Fields["nextIndex"] = Int(int64(nextIndex))
	out.Fields["numDeletedRecords"] = Int(int64(deletedRecords))
	// A completed nonempty page can still have a continuation index
	// (pagination_cursor_deleted_page/org.tsv).
	out.Fields["done"] = Bool(len(page.Coll.GetList()) > 0 || end >= len(records.Coll.GetList()))
	return out, receiver, false, true, nil
}

// paginationCursorRecordAliases caches the 15-character ID identity of records
// for the current fetch. Exact ID hits need no index. One scan per object
// handles legacy ID aliases and all misses, including purged snapshot rows.
type paginationCursorRecordAliases map[string]map[storage.ID]bool

// paginationCursorRowDeleted reports whether a pagination cursor snapshot row
// no longer resolves to a live stored record. It reuses the delete-DML
// detection surface: a deleted record stays in its object's records with the
// system deleted flag set (Engine.deleteRecord), so the check is a stored
// lookup plus that flag, and rows without a resolvable object or Id stay live.
func (vm *VM) paginationCursorRowDeleted(row Value, aliases *paginationCursorRecordAliases) bool {
	if vm == nil || vm.Org == nil || row.Kind != ValueObject {
		return false
	}
	objectName := row.Type
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		objectName = resolved
	}
	object, known := vm.Org.Objects[objectName]
	if !known {
		return false
	}
	_, id, ok := objectFieldValue(row, "Id")
	if !ok || id.Kind == ValueNull {
		return false
	}
	recordID, ok := sObjectIDFromValue(id)
	if !ok {
		return false
	}
	if stored, found := object.Records[recordID]; found {
		return stored.System.IsDeleted
	}
	if len(recordID) < 15 {
		return false
	}
	identity := recordID[:15]
	if stored, found := object.Records[identity]; found {
		return stored.System.IsDeleted
	}
	if stored, found := object.Records[storage.ID(storage.ID18(string(identity)))]; found {
		return stored.System.IsDeleted
	}
	byID, indexed := (*aliases)[objectName]
	if !indexed {
		byID = make(map[storage.ID]bool, len(object.Records))
		for id, stored := range object.Records {
			if len(id) >= 15 {
				byID[id[:15]] = stored.System.IsDeleted
			}
		}
		if *aliases == nil {
			*aliases = make(paginationCursorRecordAliases)
		}
		(*aliases)[objectName] = byID
	}
	return byID[identity]
}

func databaseObjectGetter(receiver Value, method string, args []Value, field string, fallback Value) (Value, Value, bool, bool, error) {
	if len(args) != 0 {
		return Null, receiver, false, true, fmt.Errorf("%s.%s expects 0 arguments", receiver.Type, method)
	}
	if _, value, ok := objectFieldValue(receiver, field); ok {
		return value, receiver, false, true, nil
	}
	return fallback, receiver, false, true, nil
}

func (vm *VM) isRecordLocked(id storage.ID) bool {
	if vm == nil || vm.Org == nil || id == "" {
		return false
	}
	objectName, ok := vm.sObjectNameForExistingID(string(id))
	if !ok {
		return false
	}
	_, record, ok := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, id)
	return ok && record.System.Locked
}

func (vm *VM) applyDatabaseRecordAction(op string, value Value, allOrNone bool, result *Result) ([]dml.Result, error) {
	if vm.Org == nil {
		return nil, fmt.Errorf("DML requires org state")
	}
	records, _, err := vm.recordsFromValue(value)
	if err != nil {
		return nil, err
	}
	if op == "emptyRecycleBin" {
		for _, record := range records {
			if record.ID == "" {
				return nil, newExceptionError("InvalidParameterValueException", "SObject passed into Database.emptyRecycleBin() had a null id.")
			}
		}
	}
	if err := vm.incrementLimit("dmlStatements", 1); err != nil {
		return nil, err
	}
	if err := vm.incrementLimit("dmlRows", len(records)); err != nil {
		return nil, err
	}
	if err := vm.incrementLimit("cpuTime", len(records)); err != nil {
		return nil, err
	}
	if err := vm.checkMixedDML(op, records); err != nil {
		if op == "lock" && !allOrNone && vm.approvalLockCall && strings.EqualFold(vm.mixedDML.setupObject, "PermissionSetAssignment") {
			// Native PsrFinishLockTest.lockAfterAssignment (permset_in_test
			// residuals, API 62.0 and 67.0): a partial Approval.lock after a
			// PermissionSetAssignment insert reports MIXED_DML_OPERATION in its LockResult
			// instead of throwing.
			failures := make([]dml.Result, len(records))
			for i, record := range records {
				failures[i] = mixedDMLRowFailure(record, err)
			}
			return failures, nil
		}
		return nil, err
	}
	appendTraceLazy(result, "apex.dml."+op, "apex.dml", func() map[string]any {
		return vm.traceDMLArgs(op, records, len(records))
	})
	var backup storage.OrgState
	creationBackup := vm.creationCheckpoint()
	if allOrNone {
		backup = snapshotRuntimeOrgState(vm.Org)
	}
	engine := vm.newDMLEngine(result)
	var results []dml.Result
	switch op {
	case "emptyRecycleBin":
		engine.Options.RetainEmptiedRecycleBinRecords = vm.testContext != nil
		results = engine.EmptyRecycleBin(records)
	case "lock":
		results = engine.Lock(records)
	case "unlock":
		results = engine.Unlock(records)
	default:
		return nil, fmt.Errorf("unsupported Database.%s operation", op)
	}
	if allOrNone && hasDMLFailures(results) {
		vm.Org.Replace(backup)
		creationBackup.restore()
	}
	if hasDMLSuccess(results) {
		vm.rebuildDMLObjectIndexes(records, results)
	}
	return results, nil
}

func unsupportedDatabaseDMLOverload(op string, args []Value) error {
	for _, arg := range args[1:] {
		if arg.Kind != ValueObject {
			continue
		}
		switch arg.Type {
		case "AccessLevel":
			return unsupportedCallError("Database." + op + " AccessLevel overload")
		case "Database.DMLOptions", "DMLOptions":
			return unsupportedCallError("Database." + op + " DMLOptions overload")
		}
	}
	return nil
}

func databaseDMLResultType(op string) string {
	switch op {
	case "delete":
		return "Database.DeleteResult"
	case "undelete":
		return "Database.UndeleteResult"
	case "upsert":
		return "Database.UpsertResult"
	default:
		return "Database.SaveResult"
	}
}

func databaseRecordActionResultType(op string) string {
	switch op {
	case "emptyRecycleBin":
		return "Database.EmptyRecycleBinResult"
	case "lock":
		return "Database.LockResult"
	case "unlock":
		return "Database.UnlockResult"
	default:
		return "Database.SaveResult"
	}
}

func databaseDMLException(op string, results []dml.Result, objectTypes []string) error {
	message := "DML operation failed"
	if op != "" {
		message = "Database." + op + " failed"
	}
	for _, result := range results {
		if !result.Success && result.Error != "" {
			if result.StatusCode != "" {
				message += ": " + result.StatusCode + ", " + result.Error
			} else {
				message += ": " + result.Error
			}
			break
		}
	}
	value := Object("DmlException")
	value.Fields["message"] = String(message)
	value.Fields["__dmlErrors"] = dmlExceptionErrorDetailsForOperation(op, results, objectTypes)
	return &apexThrowError{value: value}
}

func missingUpdateIDFailure(results []dml.Result) bool {
	for _, result := range results {
		if !result.Success && result.Error != "" {
			return result.StatusCode == "MISSING_ARGUMENT" && result.Error == "Id not specified in an update call"
		}
	}
	return false
}

// firstFailureHasRecordID reports that the first failed row carries its record
// id, which the update statement reports natively as "Update failed. First
// exception on row N with id ..." (custom_address_fields followup U rows).
func firstFailureHasRecordID(results []dml.Result) bool {
	for _, result := range results {
		if !result.Success && result.Error != "" {
			return result.ID != ""
		}
	}
	return false
}

// The explicit USER_MODE insert routes in record_type_visibility report
// record-type cross-reference failures as SecurityException through API 57.
func (vm *VM) legacyAnonymousRecordTypeInsertFailure(op string, result dml.Result) bool {
	if op != "insert" || result.StatusCode != "INVALID_CROSS_REFERENCE_KEY" ||
		!vm.inTopLevelAnonymousSource() ||
		!(apexversion.Range{Since: 50, Until: 58}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return false
	}
	details := dmlResultErrors(result)
	return len(details) == 1 && slices.EqualFunc(details[0].Fields, []string{"RecordTypeId"}, strings.EqualFold)
}

// Native user_mode_statement_exceptions and g2p_insert_neighbors rows
// report SecurityException through API 57 for a scalar Account missing Name,
// both within and outside runAs. The sharing_access_modes d2 rows carry that
// boundary through to explicit user-mode updates and deletes of hidden records.
func (vm *VM) legacyUserModeStatementFailure(op string, value Value, result dml.Result) bool {
	version := vm.currentSourceExecutionPolicy().APIVersion
	if result.TriggerAddError || !(apexversion.Range{Since: apexversion.MinSourceMajor, Until: 58}).Allows(version) {
		return false
	}
	// Account upserts in person-account orgs report these row failures as
	// SecurityException through API 57 on both scalar and list routes.
	if op == "upsert" && vm.accountPersonAccountsEnabled() && allAccountRecords(vm, dmlAccessRecords(value)) {
		return result.StatusCode == "INVALID_CROSS_REFERENCE_KEY" && slices.EqualFunc(result.Fields, []string{"RecordTypeId"}, strings.EqualFold) ||
			result.StatusCode == "REQUIRED_FIELD_MISSING" && slices.EqualFunc(result.Fields, []string{"LastName"}, strings.EqualFold)
	}
	// A scalar USER_MODE upsert creating a CaseShare reports the same row
	// error under SecurityException through API 57 (g2p_case_share t_grant).
	if op == "upsert" && value.Kind == ValueObject && result.UpsertCreated &&
		strings.EqualFold(vm.canonicalSObjectValueType(value), "CaseShare") {
		return result.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" ||
			result.StatusCode == "FIELD_INTEGRITY_EXCEPTION" && slices.Equal(result.Fields, []string{"CaseAccessLevel"})
	}
	// NATIVE owner_rules_more/org.tsv:106-137,218-249. Ownership denials
	// follow the same legacy exception boundary as other sharing errors.
	if op == "update" && updateRecordSharingDenied(result) && strings.EqualFold(vm.objectSharingModel(vm.canonicalSObjectValueType(value)), "Private") {
		if _, owner, ok := objectFieldValue(value, "OwnerId"); ok && owner.Kind != ValueNull {
			return true
		}
	}
	// Private Case ownership and manual-share denials use the legacy
	// exception on both the anonymous and saved explicit user-mode routes.
	if value.Kind == ValueObject && result.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" && vm.hasPrivateCaseSharing("Case") {
		object := vm.canonicalSObjectValueType(value)
		_, owner, _ := objectFieldValue(value, "OwnerId")
		if op == "insert" && strings.EqualFold(object, "CaseShare") ||
			op == "update" && strings.EqualFold(object, "Case") && owner.Kind != ValueNull {
			return true
		}
	}
	if op == "update" && result.StatusCode == "MISSING_ARGUMENT" {
		// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1K10UnAcc 50.0-68.0
		return true
	}
	if op != "insert" {
		return value.Kind == ValueObject && vm.runAsCustomSharingDenial(op, value.Type, result)
	}
	if result.StatusCode != "REQUIRED_FIELD_MISSING" {
		return false
	}
	if apexversion.AtLeast(version, 55) {
		return true
	}
	return value.Kind == ValueObject && strings.EqualFold(vm.canonicalSObjectValueType(value), "Account") &&
		len(result.Fields) == 1 && strings.EqualFold(result.Fields[0], "Name")
}

// Atomic USER_MODE list saves rejected by a trigger's addError use
// SecurityException through API 57. Failed inserts omit the rolled-back ID.
func (vm *VM) legacyUserModeTriggerException(op string, input Value, results []dml.Result, index int) error {
	failure := results[index]
	if !legacyUserModeListTriggerFailure(op, input, failure) ||
		vm.currentMethod.ClassName == "" ||
		!(apexversion.Range{Since: 50, Until: 58}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return nil
	}
	if op == "insert" && failure.ID != "" {
		results = slices.Clone(results)
		results[index].ID = ""
	}
	return legacyUserModeSecurityException(rowDMLException(op, results, vm.dmlExceptionObjectTypes(input)), "System.SecurityException")
}

// Match the record shape and overload of the captured Database failures.
func (vm *VM) legacyUserModeRowFailure(op string, args []Value, object string, result dml.Result) bool {
	account := strings.EqualFold(object, "Account")
	// Person Account profile-route captures observe these two-argument inserts
	// in both anonymous Apex and saved tests.
	if op == "insert" && len(args) == 2 && account && vm.accountPersonAccountsEnabled() {
		fields := dmlResultErrors(result)[0].Fields
		return len(fields) == 1 && ((result.StatusCode == "REQUIRED_FIELD_MISSING" &&
			(strings.EqualFold(fields[0], "Name") || strings.EqualFold(fields[0], "LastName"))) ||
			(result.StatusCode == "INVALID_CROSS_REFERENCE_KEY" && strings.EqualFold(fields[0], "RecordTypeId")))
	}
	// Top-level anonymous list inserts keep the captured legacy envelope
	// outside saved tests when the anonymous source API is legacy.
	anonymousListInsert := op == "insert" && args[0].Kind == ValueList && vm.inTopLevelAnonymousSource() &&
		(apexversion.Range{Since: 50, Until: 58}).Allows(vm.currentMethod.APIVersion)
	if !anonymousListInsert && (vm.testContext == nil || vm.currentMethod.ClassName == "" || vm.currentMethod.APIVersion == "") {
		return false
	}
	single := args[0].Kind == ValueObject
	withBoolean := len(args) == 3 && args[1].Kind == ValueBool
	if withBoolean && vm.testContext != nil && legacyUserModeListTriggerFailure(op, args[0], result) {
		return true
	}
	// GpSCaseU reports SecurityException for this scalar sharing denial through API 57.
	if single && len(args) == 2 && result.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" &&
		vm.runAsReadCaseUpdate(op, object) && vm.currentUserProfileName(vm.testContext.CurrentUser) == "Standard User" {
		record, found := vm.findOrgRecord("Case", result.ID)
		_, userOwned := vm.findOrgRecord("User", record.System.OwnerID)
		return found && !record.System.IsDeleted && userOwned && !vm.currentUserCanWriteRecord("Case", record, vm.currentUserID(), op)
	}
	if op == "update" && withBoolean && args[0].Kind == ValueList && vm.runAsCustomSharingDenial(op, object, result) {
		return true
	}
	if op == "update" && result.StatusCode == "MISSING_ARGUMENT" {
		// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1K10UnAcc 50.0-68.0
		return true
	}
	if op == "delete" {
		return single && withBoolean && account && result.StatusCode == "ENTITY_IS_DELETED"
	}
	if op == "insert" && single && withBoolean && strings.EqualFold(object, "EmailMessage") &&
		result.StatusCode == "FIELD_INTEGRITY_EXCEPTION" && slices.Equal(result.Fields, []string{"ToIds"}) {
		return true
	}
	if op == "undelete" {
		return object == "Case" && vm.explicitRunAsDMLContext() &&
			(result.StatusCode == "INSUFFICIENT_ACCESS_OR_READONLY" && result.Error == runAsObjectIDDenial ||
				result.StatusCode == "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY" && result.Error == undeleteGrantDenial)
	}
	if result.StatusCode != "REQUIRED_FIELD_MISSING" {
		return false
	}
	fields := dmlResultErrors(result)[0].Fields
	missingName := len(fields) == 1 && strings.EqualFold(fields[0], "Name")
	switch op {
	case "insert":
		if !withBoolean {
			return false
		}
		if account {
			return missingName
		}
		return args[0].Kind == ValueList && (strings.EqualFold(object, "Opportunity") && missingName ||
			strings.EqualFold(object, "Contact") && len(fields) == 1 && strings.EqualFold(fields[0], "LastName"))
	case "update":
		return single && len(args) == 2 && account && missingName
	case "upsert":
		return single && len(args) == 2 && result.ID == "" && strings.EqualFold(object, "Opportunity") &&
			slices.EqualFunc(fields, []string{"Name", "StageName", "CloseDate"}, strings.EqualFold)
	}
	return false
}

// Saved USER_MODE list inserts and updates raised SecurityException for
// trigger validation failures through source API 57.
func legacyUserModeListTriggerFailure(op string, value Value, result dml.Result) bool {
	return (op == "insert" || op == "update") && value.Kind == ValueList &&
		result.TriggerAddError && result.StatusCode == "FIELD_CUSTOM_VALIDATION_EXCEPTION"
}

// The legacy insert error omits the record ID assigned before rollback.
func legacyUserModeExceptionRows(op string, results []dml.Result, failed dml.Result) []dml.Result {
	if op != "insert" || !failed.TriggerAddError {
		return results
	}
	rows := slices.Clone(results)
	for i := range rows {
		rows[i].ID = ""
	}
	return rows
}

// legacyUserModeSecurityException keeps the DmlException message under the
// SecurityException type; the legacy exception carries no DML row details.
func legacyUserModeSecurityException(err error, exceptionType string) error {
	var thrown *apexThrowError
	if !errors.As(err, &thrown) {
		return err
	}
	return newExceptionError(exceptionType, thrown.value.Fields["message"].Text)
}

func updateRecordSharingDenied(result dml.Result) bool {
	return !result.Success && result.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" && result.Error == "insufficient access rights on record" && result.ID != ""
}

func statementDMLException(op string, results []dml.Result, objectTypes []string) error {
	if op == "update" {
		for index, result := range results {
			if updateRecordSharingDenied(result) {
				results = append([]dml.Result(nil), results...)
				id := string(result.ID)
				if len(id) > 15 {
					id = id[:15]
				}
				results[index].Error = "insufficient access rights on cross-reference id: " + id
				return rowDMLException(op, results, objectTypes)
			}
		}
	}
	// Native statements and Database calls with allOrNone report the first
	// failed row for every record operation (dml_envelope_insert and
	// dml_envelope_other rows), not a Database.<op> summary.
	if !isRecordDMLOperation(op) {
		return databaseDMLException(op, results, objectTypes)
	}
	return rowDMLException(op, results, objectTypes)
}

func isRecordDMLOperation(op string) bool {
	switch op {
	case "insert", "update", "upsert", "delete", "undelete":
		return true
	}
	return false
}

func rowDMLException(op string, results []dml.Result, objectTypes []string) error {
	return rowDMLExceptionAt(op, results, objectTypes, 0)
}

func rowDMLExceptionAt(op string, results []dml.Result, objectTypes []string, rowOffset int) error {
	err := databaseDMLException(op, results, objectTypes).(*apexThrowError)
	if rowOffset != 0 {
		for _, detail := range err.value.Fields["__dmlErrors"].Coll.GetList() {
			detail.Fields["index"] = Int(detail.Fields["index"].Int + int64(rowOffset))
		}
	}
	for index, result := range results {
		if result.Success || result.Error == "" {
			continue
		}
		identity := ""
		if result.ID != "" {
			identity = " with id " + apexIDTo18(string(result.ID))
		}
		fields := []string(nil)
		if details := dmlResultErrors(result); len(details) > 0 {
			fields = details[0].Fields
		}
		message := fmt.Sprintf("%s failed. First exception on row %d%s; first error: %s, %s: [%s]", strings.ToUpper(op[:1])+op[1:], rowOffset+index, identity, result.StatusCode, result.Error, strings.Join(fields, ", "))
		err.value.Fields["message"] = String(message)
		break
	}
	return err
}

func exceptionMessage(value Value) string {
	if value.Kind != ValueObject {
		return value.String()
	}
	if message, ok := value.Fields["message"]; ok {
		if message.Kind == ValueString {
			return message.Text
		}
		if message.Kind != ValueNull {
			return message.String()
		}
	}
	return ""
}

func dmlExceptionErrorDetails(results []dml.Result, objectTypes []string) Value {
	return dmlExceptionErrorDetailsForOperation("", results, objectTypes)
}

func dmlExceptionErrorDetailsForOperation(op string, results []dml.Result, objectTypes []string) Value {
	details := List()
	pricebookErrorReported := false
	for index, result := range results {
		if result.Success || result.Error == "" {
			continue
		}
		// Each failed row contributes its first error to the exception.
		first := dmlResultErrors(result)[0]
		// Atomic work order line inserts expose one pricebook failure,
		// including when partial DML would attach it to several rows.
		if op == "insert" && index < len(objectTypes) && objectTypes[index] == "WorkOrderLineItem" && first.WorkOrderLinePricebookInsert {
			if pricebookErrorReported {
				continue
			}
			pricebookErrorReported = true
		}
		detail := databaseErrorValue(first)
		if index < len(objectTypes) {
			detail.Fields["objectType"] = String(objectTypes[index])
		}
		detail.Fields["id"] = databaseResultIDValue(result.ID)
		detail.Fields["index"] = Int(int64(index))
		details.SetList(append(details.Coll.GetList(), detail))
	}
	return details
}

func (vm *VM) dmlExceptionObjectTypes(value Value) []string {
	if value.Kind == ValueList {
		objectTypes := make([]string, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			if item.Kind == ValueObject {
				objectTypes = append(objectTypes, vm.canonicalSObjectValueType(item))
			} else {
				objectTypes = append(objectTypes, "")
			}
		}
		return objectTypes
	}
	if value.Kind == ValueObject {
		return []string{vm.canonicalSObjectValueType(value)}
	}
	return nil
}

func (vm *VM) executeDatabaseMerge(args []Value, result *Result) (Value, error) {
	return vm.executeDatabaseMergeWithMode(args, ir.DMLModeDefault, result)
}

func (vm *VM) executeDatabaseMergeWithMode(args []Value, mode ir.DMLMode, result *Result) (out Value, outErr error) {
	if len(args) < 2 || len(args) > 4 {
		return Null, fmt.Errorf("Database.merge expects master, duplicate record(s), and optional allOrNone")
	}
	allOrNone := true
	dmlMode := vm.resolveDMLMode(mode)
	accessLevel := Value{}
	if len(args) == 3 {
		if isDatabaseAccessLevelValue(args[2]) {
			dmlMode = databaseAccessLevelSecurityMode(args[2])
			accessLevel = args[2]
		} else if args[2].Kind != ValueBool {
			return Null, fmt.Errorf("Database.merge allOrNone expects Boolean")
		} else {
			allOrNone = args[2].Bool
		}
	}
	if len(args) == 4 {
		if args[2].Kind != ValueBool {
			return Null, fmt.Errorf("Database.merge allOrNone expects Boolean")
		}
		if !isDatabaseAccessLevelValue(args[3]) {
			return Null, fmt.Errorf("Database.merge AccessLevel overload expects AccessLevel")
		}
		allOrNone = args[2].Bool
		dmlMode = databaseAccessLevelSecurityMode(args[3])
		accessLevel = args[3]
	}
	if vm.Org == nil {
		return Null, fmt.Errorf("DML requires org state")
	}
	master, _, err := vm.recordsFromValue(args[0])
	if err != nil {
		return Null, err
	}
	if len(master) != 1 {
		return Null, fmt.Errorf("Database.merge master expects one sObject")
	}
	if master[0].ID == "" {
		// Missing merge identity precedes allOrNone handling.
		return Null, newExceptionError("System.StringException", "Invalid id: null")
	}
	if strings.EqualFold(master[0].Object, "Knowledge__kav") {
		// No user can delete an article version.
		// NATIVE knowledge_access_by_user/org.tsv istest N1K7SMerge 50.0-68.0
		if err := vm.chargeDMLStatement(1); err != nil {
			return Null, err
		}
		failure := dmlFailure(master[0].ID, "Merge requires delete permissions on the standard object", "INSUFFICIENT_ACCESS_OR_READONLY", nil)
		if allOrNone {
			return Null, rowDMLException("merge", []dml.Result{failure}, []string{master[0].Object})
		}
		return vm.mergeResultValue(master[0].ID, args[1].Kind == ValueList, []dml.Result{failure}), nil
	}
	duplicateInput := args[1]
	if records, ok := vm.deleteIDsToSObjects(duplicateInput); ok {
		duplicateInput = records
	}
	duplicateInput = duplicateInput.asOfNow()
	duplicates, _, err := vm.recordsFromValue(duplicateInput)
	if err != nil {
		return Null, err
	}
	if dmlMode == "USER_MODE" {
		if field := vm.defaultRunAsAccountField(master[0].Object, args[0]); field != "" && mode == ir.DMLModeDefault && !isDatabaseAccessLevelValue(accessLevel) {
			objectPermission, fieldPermission := userModeDMLPermissions("update")
			fields, err := vm.userModeDMLRecordAccess("update", args[0], objectPermission, fieldPermission, "", allOrNone)
			if err == nil && len(fields) == 1 && strings.EqualFold(fields[0], field) {
				// The captured merge reports the master's denied field as an invalid update field.
				failure := dmlFailure(master[0].ID, master[0].Object+": bad field names on insert/update call: "+fields[0], "INVALID_FIELD_FOR_INSERT_UPDATE", fields)
				if allOrNone {
					return Null, rowDMLException("merge", []dml.Result{failure}, []string{master[0].Object})
				}
				return vm.mergeResultValue(master[0].ID, args[1].Kind == ValueList, []dml.Result{failure}), nil
			}
		}
		if err := vm.enforceUserModeDMLAccess("update", args[0], accessLevel); err != nil {
			return Null, err
		}
		if err := vm.enforceUserModeDMLAccess("delete", duplicateInput, accessLevel); err != nil {
			return Null, err
		}
	}
	if err := vm.enforceDMLRecordAccess("update", args[0], "", dmlMode == "USER_MODE", false, false); err != nil {
		return Null, err
	}
	if err := vm.enforceDMLRecordAccess("delete", duplicateInput, "", dmlMode == "USER_MODE", false, false); err != nil {
		return Null, err
	}
	recordsForChecks := append([]storage.Record{master[0]}, duplicates...)
	if err := vm.incrementLimit("dmlStatements", 1); err != nil {
		return Null, err
	}
	// A merge counts as one row, however many records it takes away.
	// NATIVE merge_delete_flows/org.tsv istest 50.0 62.0 67.0 68.0.
	if err := vm.incrementLimit("dmlRows", 1); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("cpuTime", len(recordsForChecks)); err != nil {
		return Null, err
	}
	if err := vm.checkMixedDML("merge", recordsForChecks); err != nil {
		if !allOrNone {
			failure := mixedDMLRowFailure(master[0], err)
			return vm.mergeResultValue(master[0].ID, args[1].Kind == ValueList, []dml.Result{failure}), nil
		}
		return Null, err
	}
	appendTraceLazy(result, "apex.dml.merge", "apex.dml", func() map[string]any {
		return vm.traceDMLArgs("merge", recordsForChecks, len(recordsForChecks))
	})
	// NATIVE merge_refusal_stages/org.tsv. Reparent and delete the losers
	// before the master update. A refusal at any stage rejects the group.
	point := vm.beginDMLRollbackPoint(true, false)
	accepted := false
	var flows deleteAttempt
	defer func() {
		if accepted {
			vm.finishDMLRollbackPoint(point)
		} else if err := vm.restoreSaveAttempt(point); err != nil {
			out, outErr = Null, err
		}
		flows.finish(accepted)
	}()
	reject := func(failures []dml.Result) (Value, error) {
		if allOrNone && hasDMLFailures(failures) {
			return Null, databaseDMLException("merge", failures, vm.dmlExceptionObjectTypes(duplicateInput))
		}
		return vm.mergeResultValue(master[0].ID, args[1].Kind == ValueList, failures), nil
	}
	found, err := vm.oldRecords("update", master)
	if err != nil {
		return Null, err
	}
	duplicateBefore, err := vm.oldRecords("delete", duplicates)
	if err != nil {
		return Null, err
	}
	beforeTriggerOld := duplicateBefore
	if flowEngine := vm.flowsBeforeMerge(duplicates, result); flowEngine != nil {
		flows.end = vm.beginFlowAttempt(result)
		flowPoint := vm.beginDMLRollbackPoint(true, false)
		refused, whole := flowEngine.RunMergeFlows(duplicates, false)
		if !whole {
			if err := vm.restoreSaveAttempt(flowPoint); err != nil {
				return Null, err
			}
			flows.finish(false)
			flows.end = vm.beginFlowAttempt(result)
			flowEngine = vm.flowsBeforeMerge(duplicates, result)
			refused, _ = flowEngine.RunMergeFlows(duplicates, true)
		} else {
			vm.finishDMLRollbackPoint(flowPoint)
		}
		if refused != nil {
			return reject([]dml.Result{*refused})
		}
		if beforeTriggerOld, err = vm.oldRecords("delete", duplicates); err != nil {
			return Null, err
		}
	}
	if failures, err := vm.runTriggers(triggerTimingBefore, "delete", duplicates, beforeTriggerOld, result); err != nil {
		return Null, err
	} else if hasDMLFailures(failures) {
		return reject(vm.refusedMergeDeletes(failures))
	}
	// The save of the master starts from what the delete triggers left of it.
	masterBefore, err := vm.oldRecords("update", master)
	if err != nil {
		return Null, err
	}

	engine := vm.newDMLEngine(result)
	if vm.testContext != nil {
		vm.testContext.changeMerging = true
	}
	results := engine.Merge(storage.Record{Object: master[0].Object, ID: master[0].ID}, duplicates)
	if vm.testContext != nil {
		vm.testContext.changeMerging = false
	}
	if len(results) == 0 || hasDMLFailures(results) {
		return reject(results)
	}
	markMergeDuplicateOldRecords(duplicateBefore, master[0].ID)
	merged, err := vm.oldRecords("update", master)
	if err != nil {
		return Null, err
	}
	if failures, err := vm.runTriggers(triggerTimingAfter, "delete", duplicates, duplicateBefore, result); err != nil {
		return Null, err
	} else if hasDMLFailures(failures) {
		return reject(vm.refusedMergeDeletes(failures))
	}
	stored, err := vm.oldRecords("update", master)
	if err != nil {
		return Null, err
	}
	keepNestedWrites(&masterBefore[0], merged[0], stored[0])

	// A lookup that the caller only read must not hide what a trigger stored.
	// One that the caller changed is an edit, and the update triggers see it.
	vm.removeMergedLookups(&master[0], &found[0], duplicates)
	originalMaster := master
	master = vm.hydrateUpdateTriggerRecords(master, masterBefore)
	if failures, err := vm.runTriggers(triggerTimingBefore, "update", master, masterBefore, result); err != nil {
		return Null, err
	} else if hasDMLFailures(failures) {
		return reject(failures)
	}
	removeUnchangedHydratedDMLFields(master, originalMaster, masterBefore)
	vm.removeMergedLookups(&master[0], nil, duplicates)
	if vm.testContext != nil {
		vm.testContext.changeMerging = true
	}
	updated := engine.UpdateMergeMaster(master[0])
	if vm.testContext != nil {
		vm.testContext.changeMerging = false
	}
	if !updated.Success {
		return reject([]dml.Result{updated})
	}
	afterMaster, err := vm.afterRecords("update", master, []dml.Result{updated})
	if err != nil {
		return Null, err
	}
	if failures, err := vm.runTriggers(triggerTimingAfter, "update", afterMaster, masterBefore, result); err != nil {
		return Null, err
	} else if hasDMLFailures(failures) {
		return reject(failures)
	}
	accepted = true
	return vm.mergeResultValue(master[0].ID, args[1].Kind == ValueList, results), nil
}

// refusedMergeDeletes names the status code of a losing record whose delete a
// trigger refuses. The master's update keeps FIELD_CUSTOM_VALIDATION_EXCEPTION.
// NATIVE merge_refusal_stages/org.tsv merge1BD, merge1AD, merge2BD, merge2AD
// istest 50.0 62.0 67.0 68.0. Apex saved before API 50 keeps the code of v0.5.4.
func (vm *VM) refusedMergeDeletes(failures []dml.Result) []dml.Result {
	if !vm.newRefusals() {
		return failures
	}
	for i := range failures {
		if !failures[i].TriggerAddError {
			continue
		}
		failures[i].StatusCode = "DELETE_FAILED"
		for j := range failures[i].Errors {
			failures[i].Errors[j].StatusCode = "DELETE_FAILED"
		}
	}
	// One error stands for the whole merge, at index 0 (NATIVE
	// merge_delete_flows/org.tsv *_two_after_statement istest 50.0 62.0 67.0 68.0).
	if first := slices.IndexFunc(failures, func(row dml.Result) bool { return !row.Success && row.Error != "" }); first >= 0 {
		return failures[first : first+1]
	}
	return failures
}

func markMergeDuplicateOldRecords(records []storage.Record, masterID storage.ID) {
	if masterID == "" {
		return
	}
	for i := range records {
		if records[i].Fields == nil {
			records[i].Fields = make(map[string]storage.Value)
		}
		records[i].Fields["MasterRecordId"] = storage.IDValue(masterID)
	}
}

// keepNestedWrites gives the master the fields that a trigger on a duplicate
// saved between the two reads. The re-linked lookups of the merge itself are
// the same in both and stay as they were before it.
func keepNestedWrites(master *storage.Record, merged, stored storage.Record) {
	if master.Fields == nil {
		master.Fields = make(map[string]storage.Value)
	}
	for name, value := range stored.Fields {
		if old, had := merged.Fields[name]; !had || !storage.ValuesEqual(old, value) {
			master.Fields[name] = value
			delete(master.ExplicitNulls, name)
		}
	}
	for name := range merged.Fields {
		if _, kept := stored.Fields[name]; !kept {
			delete(master.Fields, name)
		}
	}
	for name, null := range stored.ExplicitNulls {
		if null && !merged.ExplicitNulls[name] {
			delete(master.Fields, name)
			if master.ExplicitNulls == nil {
				master.ExplicitNulls = make(map[string]bool)
			}
			master.ExplicitNulls[name] = true
		}
	}
	master.System = stored.System
}

// removeMergedLookups leaves out of the master's save its lookups to a
// duplicate. The merge has re-linked them, and the Ids read before it are old.
// With found, the master as the merge found it, a lookup that differs stays.
func (vm *VM) removeMergedLookups(master, found *storage.Record, duplicates []storage.Record) {
	merged := make(map[storage.ID]bool, len(duplicates))
	for _, duplicate := range duplicates {
		merged[storage.IDIdentityKey(duplicate.ID)] = true
	}
	pointsAtMerged := func(value storage.Value) bool {
		id := storageValueIDText(value)
		return id != "" && merged[storage.IDIdentityKey(storage.ID(id))]
	}
	object, _ := vm.resolveObjectName(master.Object)
	definition := vm.Org.Objects[object].Definition
	fields := maps.Clone(master.Fields)
	for name, value := range master.Fields {
		if !pointsAtMerged(value) {
			continue
		}
		if found != nil {
			old, _ := found.GetField(name)
			if !storage.IDsEqual(storage.ID(storageValueIDText(old)), storage.ID(storageValueIDText(value))) {
				continue
			}
		}
		if _, field, ok := storage.ResolveFieldDefinition(definition, vm.Org.Namespace, name); ok && field.Type == storage.FieldReference {
			delete(fields, name)
		}
	}
	master.Fields = fields
}

func (vm *VM) mergeResultValue(masterID storage.ID, listInput bool, results []dml.Result) Value {
	// One master and its duplicate list form one atomic merge operation, even
	// when the Database overload reports failures instead of throwing them.
	group := dml.Result{ID: masterID, Success: true}
	if len(results) == 0 {
		group = dml.Result{ID: masterID, Error: "merge requires duplicate records", StatusCode: "MISSING_ARGUMENT"}
	}
	// Apex saved before API 50 gets the empty slot, as in v0.5.4.
	refused := vm.newRefusals() && hasDMLFailures(results)
	for _, result := range results {
		if !result.Success {
			if refused && result.Error == "" {
				continue // A trigger's list has an empty slot for each other record.
			}
			group = result
			group.ID = masterID
			group.MergedRecordIDs = nil
			group.UpdatedRelatedIDs = nil
			break
		}
		group.MergedRecordIDs = append(group.MergedRecordIDs, result.MergedRecordIDs...)
		group.UpdatedRelatedIDs = append(group.UpdatedRelatedIDs, result.UpdatedRelatedIDs...)
	}
	results = []dml.Result{group}
	values := make([]Value, 0, len(results))
	for _, dmlResult := range results {
		row := Object("Database.MergeResult")
		row.Fields["success"] = Bool(dmlResult.Success)
		row.Fields["id"] = databaseResultIDValue(dmlResult.ID)
		row.Fields["error"] = String(dmlResult.Error)
		mergedIDs := List()
		for _, id := range dmlResult.MergedRecordIDs {
			mergedIDs.SetList(append(mergedIDs.Coll.GetList(), databaseResultIDValue(id)))
		}
		row.Fields["mergedRecordIds"] = mergedIDs
		updatedRelatedIDs := List()
		for _, id := range dmlResult.UpdatedRelatedIDs {
			updatedRelatedIDs.SetList(append(updatedRelatedIDs.Coll.GetList(), databaseResultIDValue(id)))
		}
		row.Fields["updatedRelatedIds"] = updatedRelatedIDs
		row.Fields["errors"] = databaseErrorsList(dmlResult, "Database.MergeResult")
		values = append(values, row)
	}
	if listInput {
		return List(values...)
	}
	if len(values) == 0 {
		return Null
	}
	return values[0]
}

func (vm *VM) externalIDFieldName(value Value) (string, error) {
	switch value.Kind {
	case ValueString:
		return value.Text, nil
	case ValueObject:
		if isSObjectFieldTokenType(value.Type) {
			field, ok := value.Fields["field"]
			if !ok || field.Kind != ValueString {
				return "", fmt.Errorf("Database.upsert external id field token is missing field name")
			}
			return field.Text, nil
		}
	}
	return "", fmt.Errorf("Database.upsert external id field expects Schema.SObjectField")
}

func (vm *VM) populateDMLResultFields(value *Value, results []dml.Result, operation string) {
	if value.Kind == ValueList {
		for i := range value.Coll.GetList() {
			if i >= len(results) || !results[i].Success {
				continue
			}
			vm.populateDMLResultFields(&value.Coll.GetList()[i], results[i:i+1], operation)
		}
		return
	}
	if len(results) > 0 && results[0].Success && value.Kind == ValueObject {
		defer vm.heapBoundNativeWrite(value)()
		id := results[0].ID
		value.Fields["Id"] = platformScalar("Id", string(id))
		if vm.Org == nil || id == "" {
			return
		}
		markDMLAccessibleFields(value)
		objectName, ok := vm.resolveObjectName(value.Type)
		if !ok {
			return
		}
		record, ok := vm.Org.Objects[objectName].Records[id]
		if !ok {
			return
		}
		// DML returns the Id, but does not refresh caller timestamp fields.
		// Keep stored timestamps intact for queries and preserve any values
		// the caller already loaded before an update.
		fields := record.System
		fields.CreatedDate = ""
		fields.LastModifiedDate = ""
		// A default owner belongs to the stored row, not the caller's lookup.
		if vm.Org.Objects[objectName].Definition.Fields["OwnerId"].Type == storage.FieldReference {
			fields.OwnerID = ""
		}
		putSystemFields(*value, fields)
	}
}

func deleteObjectField(fields map[string]Value, name string) {
	if fields == nil {
		return
	}
	for candidate := range fields {
		if strings.EqualFold(candidate, name) {
			delete(fields, candidate)
		}
	}
}

func (vm *VM) hydrateCloneRecordTypeID(source Value, clone *Value) {
	if vm == nil || clone == nil || clone.Kind != ValueObject || clone.Fields == nil {
		return
	}
	if _, existing, ok := objectFieldValue(*clone, "RecordTypeId"); ok && existing.Kind != ValueNull && isExplicitSObjectField(*clone, "RecordTypeId") {
		return
	}
	sourceID := sObjectIDFromFields(source.Fields)
	if sourceID == "" {
		return
	}
	record, ok := vm.findOrgRecord(source.Type, sourceID)
	if !ok {
		return
	}
	recordTypeID, ok := record.Fields["RecordTypeId"]
	if !ok || recordTypeID.Kind == storage.ValueNull {
		return
	}
	clone.Fields["RecordTypeId"] = vmValueFromStorage(recordTypeID)
	markExplicitSObjectField(clone, "RecordTypeId")
}

func markDMLAccessibleFields(value *Value) {
	if value == nil || value.Kind != ValueObject {
		return
	}
	// DML does not widen an existing SOQL caller's selected-field view.
	// Caller-created records already marked by earlier DML keep their defaults.
	if selected, queried := value.Fields[sobjectQueriedFieldsField]; queried && selected.Kind == ValueMap && !dmlAccessibleSObject(*value) {
		return
	}
	value.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(value.Type, dmlVisibleSObjectFields(value))
	value.Fields[sobjectDMLAccessibleField] = Bool(true)
}

func hasDMLFailures(results []dml.Result) bool {
	for _, result := range results {
		if !result.Success && result.Error != "" {
			return true
		}
	}
	return false
}

func (vm *VM) preflightUpdateIdentityFailures(records []storage.Record) []dml.Result {
	var out []dml.Result
	for i, record := range records {
		failure, failed := vm.preflightUpdateIdentityFailure(record)
		if !failed {
			if out != nil {
				out[i] = dml.Result{ID: record.ID, Success: true}
			}
			continue
		}
		if out == nil {
			out = make([]dml.Result, len(records))
			for j := 0; j < i; j++ {
				out[j] = dml.Result{ID: records[j].ID, Success: true}
			}
		}
		out[i] = failure
	}
	return out
}

func (vm *VM) preflightUpdateIdentityFailure(record storage.Record) (dml.Result, bool) {
	if record.ID == "" {
		return dmlFailure(record.ID, "Id not specified in an update call", "MISSING_ARGUMENT", nil), true
	}
	objectName := record.Object
	if canonical, ok := vm.resolveObjectName(record.Object); ok {
		objectName = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return dmlFailure(record.ID, "dml: unknown object "+record.Object, "INVALID_TYPE", nil), true
	}
	if storedID, existing, found := storage.LookupRecordByID(object.Records, record.ID); found {
		if existing.System.IsDeleted {
			if vm.inAfterUndeleteTrigger() {
				return dml.Result{}, false
			}
			failure := dmlFailure(storedID, "entity is deleted", "ENTITY_IS_DELETED", nil)
			failure.RowDeleted = true
			return failure, true
		}
		return dml.Result{}, false
	}
	if dml.IsPurgedUpdateTarget(object, record.ID, vm.currentMethod.APIVersion) && vm.testContext == nil &&
		(vm.toolingExecuteAnonymous && vm.inTopLevelAnonymousSource() || vm.currentAsyncKind == "Future" && vm.platformEventSubscriberRoute == platformEventSubscriber) {
		failure := dmlFailure(record.ID, "entity is deleted", "ENTITY_IS_DELETED", nil)
		failure.RowDeleted = true
		return failure, true
	}
	if prefix := object.Definition.KeyPrefix; prefix != "" && !strings.HasPrefix(string(record.ID), prefix) {
		return dmlFailure(record.ID, "dml: id "+string(record.ID)+" does not belong to "+record.Object, "INVALID_FIELD", []string{"Id"}), true
	}
	return dmlFailure(record.ID, "invalid cross reference id", "INVALID_CROSS_REFERENCE_KEY", nil), true
}

// The query alias remains on the row after assignment to the lookup itself.
func preflightChildLookupAliasUpdates(records []storage.Record, targets []*Value, failures []dml.Result) []dml.Result {
	for i, target := range targets {
		if target == nil || !target.Fields[sobjectRejectChildLookupAliasField].Bool || failures != nil && !failures[i].Success {
			continue
		}
		alias := target.Fields[sobjectChildLookupAliasField].Text
		if alias == "" {
			continue
		}
		if failures == nil {
			failures = make([]dml.Result, len(records))
			for j, record := range records {
				failures[j] = dml.Result{ID: record.ID, Success: true}
			}
		}
		message := fmt.Sprintf("%s: bad field names on insert/update call: %s", records[i].Object, alias)
		failures[i] = dmlFailure(records[i].ID, message, "INVALID_FIELD_FOR_INSERT_UPDATE", []string{alias})
	}
	return failures
}

// A user-mode insert treats each populated SOQL child relationship as an
// invalid input field. The storage record omits child lists, so inspect the
// Apex input while its query projection is still available.
func (vm *VM) queriedChildInsertFailure(record storage.Record, target *Value) dml.Result {
	if target == nil {
		return dml.Result{}
	}
	selected := target.Fields[sobjectQueriedFieldsField]
	if selected.Kind != ValueMap {
		return dml.Result{}
	}
	var fields []string
	for field, value := range target.Fields {
		if value.Kind == ValueList && len(value.Coll.GetList()) != 0 && queriedSObjectFieldsMapIncludes(selected, field) &&
			vm.isChildRelationshipField(vm.Org.Objects[record.Object].Definition, field) {
			fields = append(fields, field)
		}
	}
	if len(fields) == 0 {
		return dml.Result{}
	}
	sort.Strings(fields)
	message := fmt.Sprintf("%s: bad field names on insert/update call: %s", record.Object, strings.Join(fields, ", "))
	return dmlFailure(record.ID, message, "INVALID_FIELD_FOR_INSERT_UPDATE", fields)
}

func dmlFailure(id storage.ID, message, statusCode string, fields []string) dml.Result {
	copiedFields := append([]string(nil), fields...)
	return dml.Result{
		ID:         id,
		Success:    false,
		Error:      message,
		StatusCode: statusCode,
		Fields:     copiedFields,
		Errors: []dml.Error{{
			Message:    message,
			StatusCode: statusCode,
			Fields:     append([]string(nil), copiedFields...),
		}},
	}
}

func dmlResultsFromTargets(records []storage.Record, targets []*Value) []dml.Result {
	if len(targets) == 0 {
		return nil
	}
	values := make([]Value, len(targets))
	for i, target := range targets {
		if target == nil {
			continue
		}
		values[i] = *target
	}
	return dmlResultsFromSObjectErrors(records, values)
}

func filterDMLInputs(records, before []storage.Record, targets []*Value, failures []dml.Result) ([]storage.Record, []storage.Record, []*Value) {
	filteredRecords := make([]storage.Record, 0, len(records))
	filteredBefore := make([]storage.Record, 0, len(before))
	filteredTargets := make([]*Value, 0, len(targets))
	for i, record := range records {
		if i < len(failures) && !failures[i].Success && failures[i].Error != "" {
			continue
		}
		filteredRecords = append(filteredRecords, record)
		if i < len(before) {
			filteredBefore = append(filteredBefore, before[i])
		}
		if i < len(targets) {
			filteredTargets = append(filteredTargets, targets[i])
		}
	}
	return filteredRecords, filteredBefore, filteredTargets
}

func mergeDMLResults(failures, successes []dml.Result) []dml.Result {
	out := make([]dml.Result, len(failures))
	successIndex := 0
	for i, failure := range failures {
		if !failure.Success && failure.Error != "" {
			out[i] = failure
			continue
		}
		if successIndex < len(successes) {
			out[i] = successes[successIndex]
			successIndex++
		}
	}
	return out
}

func (vm *VM) beginDMLRollbackPoint(enabled, forceSnapshot bool) *dml.SaveAttempt {
	if !enabled || vm == nil || vm.Org == nil {
		return nil
	}
	parent, previous := vm.saveAttempt, vm.isolationJournal
	scope := dml.SaveScope{}
	if forceSnapshot {
		vm.recordSnapshotDMLRollbackPoint()
		org := snapshotRuntimeOrgState(vm.Org)
		scope.RestoreOrg = func() { vm.Org.Replace(org) }
	} else if previous == nil {
		vm.isolationJournal = storage.NewIsolationJournal(vm.Org)
		vm.recordTemporaryDMLJournalPoint()
	} else {
		vm.recordJournalDMLRollbackPoint()
	}
	scope.Journal = vm.isolationJournal
	effects := vm.snapshotSideEffects()
	scope.RestoreEffects = func() { vm.restoreSideEffects(effects, !forceSnapshot) }
	statements, rows, mails := vm.limits.DMLStatements, vm.limits.DMLRows, vm.limits.EmailInvokes
	queries, queryRows, flowAggregates := vm.limits.Queries, vm.limits.QueryRows, vm.limits.flowAggregates
	immediate := vm.limits.PublishImmediateDML
	scope.RestoreCharges = func(queueable int) {
		// NATIVE queueable_retry_counts/org.tsv. Only accepted submissions
		// used both slots. Other async work keeps its charges.
		vm.limits.QueueableJobs -= queueable
		vm.limits.AsyncJobs -= queueable
		// NATIVE save_nested_charges_granted/org.tsv. Explicit rollback
		// keeps these charges and never calls this hook.
		vm.limits.Queries, vm.limits.QueryRows = queries, queryRows
		vm.restoreFlowAggregates(flowAggregates)
		vm.limits.PublishImmediateDML = immediate
		vm.limits.DMLStatements, vm.limits.DMLRows, vm.limits.EmailInvokes = statements, rows, mails
	}
	scope.Release = func() {
		vm.saveAttempt = parent
		if previous == nil && !forceSnapshot {
			vm.isolationJournal = previous
		}
		vm.queueRefusedFutures()
	}
	vm.saveAttempt = dml.BeginSaveAttempt(parent, scope)
	return vm.saveAttempt
}

func (vm *VM) finishDMLRollbackPoint(point *dml.SaveAttempt) {
	point.Keep()
}

// failPartialAutomation rolls the statement back for an automation failure
// that escapes as an exception. applyDeferredAutomation has already restored
// an atomic statement; a partial one rolls back here, as it does for an
// unhandled trigger failure on its own records.
func (vm *VM) failPartialAutomation(allOrNone bool, rollback *dml.SaveAttempt, err error) error {
	if !allOrNone {
		if rollbackErr := vm.restoreSaveAttempt(rollback); rollbackErr != nil {
			return rollbackErr
		}
	}
	return err
}

// The statement was charged at entry. Discard only nested charges.
// NATIVE upsert_order/org.tsv nestedKey, nestedUncaught and flowAfter.
func (vm *VM) restoreSaveAttempt(point *dml.SaveAttempt) error {
	return point.DiscardSave()
}

// NATIVE retry_worker_reservations/org.tsv:114-145. A trigger veto
// discards the job but reserves its signature until transaction rollback.
func (vm *VM) restoreRefusedRows(point *dml.SaveAttempt, failures []dml.Result) error {
	if len(vm.queueableDuplicateSignatures) == 0 || !slices.ContainsFunc(failures, func(row dml.Result) bool { return row.TriggerAddError }) {
		return vm.restoreSaveAttempt(point)
	}
	reserved := maps.Clone(vm.queueableDuplicateSignatures)
	if err := vm.restoreSaveAttempt(point); err != nil {
		return err
	}
	for signature, job := range reserved {
		if vm.queueableDuplicateSignatures[signature] == "" {
			vm.reserveQueueableSignature(signature, job)
		}
	}
	return nil
}

func (vm *VM) restoreDMLRollbackPoint(point *dml.SaveAttempt) error {
	return point.TakeBack()
}

func mergeDMLFailuresInPlace(target, source []dml.Result) {
	for i, failure := range source {
		if i >= len(target) || failure.Success || failure.Error == "" {
			continue
		}
		if target[i].Error == "" {
			target[i] = failure
			continue
		}
		combinedErrors := append(dmlResultErrors(target[i]), dmlResultErrors(failure)...)
		target[i].Error += "; " + failure.Error
		target[i].StatusCode = failure.StatusCode
		target[i].Fields = append(target[i].Fields, failure.Fields...)
		target[i].Errors = combinedErrors
	}
}

func (vm *VM) applyDML(op string, value Value, allOrNone bool, externalIDField string, options dml.Options, result *Result) ([]dml.Result, error) {
	return vm.applyDMLWithAccessPolicy(op, value, allOrNone, externalIDField, options, result, false, false, "", 0)
}

func (vm *VM) applyDMLWithRecordAccess(op string, value Value, allOrNone bool, externalIDField string, options dml.Options, result *Result, resolvedMode, scope string, rejectedRows int) ([]dml.Result, error) {
	return vm.applyDMLWithRowFailures(op, value, allOrNone, externalIDField, options, result, resolvedMode, scope, rejectedRows, nil)
}

func (vm *VM) applyDMLWithRowFailures(op string, value Value, allOrNone bool, externalIDField string, options dml.Options, result *Result, resolvedMode, scope string, rejectedRows int, refusals []dml.Result) ([]dml.Result, error) {
	parents := &parentLookup{VM: vm}
	options.UserModePermissionSetID = scope
	userMode := resolvedMode == "USER_MODE"
	// Preserve the existing explicit USER_MODE exception boundary. The API 53
	// with-sharing contract reports denied rows through Database save results.
	if userMode {
		deployedCaseUpdate := options.ExplicitUserMode && options.UpdateSharingReadOnly
		checksRowAccess := op != "undelete" || scope == ""
		checked := value
		if refusals != nil && value.Kind == ValueList {
			checked = setupInsertRowsRemaining(value, refusals)
		}
		if err := parents.preflightRecordAccess(op, checked, externalIDField, true, checksRowAccess, deployedCaseUpdate, !allOrNone && scope == ""); err != nil {
			return nil, err
		}
	}
	// NATIVE direct_deletes and catalog_deletes. Deletes in the runAs block
	// enforce sharing even in older code. A called method keeps its own mode.
	directDelete := op == "delete" && vm.inUserRunAsFrame() && vm.projectPermissionsApply()
	check := userMode || !vm.currentTrigger && (directDelete || strings.EqualFold(vm.currentSharingMode(), "with sharing"))
	return parents.applyDMLWithAccessPolicy(op, value, allOrNone, externalIDField, options, result, check, true, resolvedMode, rejectedRows, refusals)
}

func (vm *VM) applyDMLWithAccessPolicy(op string, value Value, allOrNone bool, externalIDField string, options dml.Options, result *Result, checkRecordAccess, checkApexIdentity bool, resolvedMode string, rejectedRows int, triggerPasses ...dmlTriggerPass) (out []dml.Result, outErr error) {
	return (&parentLookup{VM: vm}).applyDMLWithAccessPolicy(op, value, allOrNone, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, rejectedRows, nil, triggerPasses...)
}

func (parents *parentLookup) applyDMLWithAccessPolicy(op string, value Value, allOrNone bool, externalIDField string, options dml.Options, result *Result, checkRecordAccess, checkApexIdentity bool, resolvedMode string, rejectedRows int, rowFailures []dml.Result, triggerPasses ...dmlTriggerPass) (out []dml.Result, outErr error) {
	vm := parents.VM
	options.ApexKeepsPartnerActivation = true
	if vm.Org == nil {
		return nil, fmt.Errorf("DML requires org state")
	}
	vm.dmlDepth++
	defer func() { vm.dmlDepth-- }()
	value = value.asOfNow()
	if err := validateDMLListEntries(value); err != nil {
		return nil, err
	}
	if value.Kind == ValueList && len(value.Coll.GetList()) > 1 {
		options.ApexMultirowInput = true
	}
	// The captured custom-key duplicate behavior is scalar. Keep the list
	// route on its shipping path, even if partial DML later filters the list.
	if op == "upsert" && value.Kind == ValueList {
		options.PreserveCustomKeyUpsertList = true
	}
	var records []storage.Record
	var targets []*Value
	var err error
	var pass dmlTriggerPass
	if len(triggerPasses) > 0 {
		pass = triggerPasses[0]
	}
	nestedPass := pass.operationSize != 0 || pass.attempt != 0
	if nestedPass {
		records, targets, err = parents.recordsFromTriggerRetryInput(value)
	} else {
		vm.recordDMLRecordConversion(false)
		parents.ownRows = pass.ownRows
		records, targets, err = parents.recordsFromValueUnchecked(value)
	}
	parents.ownRows, pass.ownRows = false, false // Triggers can keep the rows.
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	permissions, mixedObjects := dmlInputTypes(records)
	// A single-object chunk or retry does not make a mixed statement typed.
	if !nestedPass && checkApexIdentity && value.Kind == ValueList && !mixedObjects {
		pass.apexListType = value.Type
	}
	// Only the statement writes to the caller. Its original targets line up
	// with the results after all filters, chunks and retries have returned.
	// A save inside a trigger is a statement of its own.
	// NATIVE ids_during_a_large_save/org.tsv, errors_on_the_callers_records/org.tsv
	if !nestedPass && !pass.unread {
		defer func(callers []*Value) {
			if outErr != nil || len(out) == 0 || allOrNone && hasDMLFailures(out) {
				return
			}
			vm.writeSavedRows(callers, out, op)
		}(targets)
	}
	if options.SavedLoadedInsertAPI != "" && (vm.hasAutomationForDML(records) ||
		vm.hasTriggerForDML(triggerTimingBefore, op, records) || vm.hasAfterTriggerForDML(op, records)) {
		options.SavedLoadedInsertAPI = ""
		options.SavedLoadedInsertCleared = false
		options.SavedLoadedInsertDeepCloned = false
	}
	if options.SavedLoadedInsertCleared && dml.SavedLoadedInsertCaptured(options.SavedLoadedInsertAPI) {
		if options.SavedLoadedInsertDeepCloned {
			return nil, savedClearedDeepCloneInsertException()
		}
		return nil, savedClearedInsertFault()
	}
	if op == "insert" && !nestedPass {
		if err := vm.savedWorkCapacityInsertFault(value, records); err != nil {
			return nil, err
		}
	}
	if op == "update" && !options.ExplicitUserMode && vm.inTopLevelAnonymousSource() && recordsIncludeObject(records, "PermissionSetAssignment") {
		api, _ := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
		options.AnonymousAssignmentRevoke = api >= 57 && api <= 68
	}
	if permissions {
		// A later describe reads the new grants (custom_profile_access L2Grant,
		// step fieldAdded; L2Ro changeModify, a set given Modify All Data).
		defer vm.expirePermissionDescribes()
	}
	if (op == "insert" || op == "upsert") && recordsIncludeObject(records, "PermissionSetAssignment") {
		defer func() {
			if outErr == nil {
				vm.markTestAssignedPermissionSets(out)
			}
		}()
	}
	if op == "delete" {
		for i := range records {
			records[i].Object = vm.recordFeedDeleteObject(records[i].Object, records[i].ID)
		}
	}
	// Preserve the original operation size across chunking and partial retries.
	if pass.operationSize == 0 {
		pass.operationSize = len(records)
	}
	if err := vm.generatedHistoryDMLBoundary(op, records); err != nil {
		return nil, err
	}
	options.ApexUserMode = resolvedMode == "USER_MODE"
	options.IsolatedApexTest = op == "insert" && checkApexIdentity && vm.testContext != nil && !vm.testContext.SeeAllData
	options.ApexValidateCustomLookupInsert = op == "insert" && checkApexIdentity
	options.AllowTestHistoryInsert = options.AllowTestHistoryInsert && op == "insert" && vm.allowTestHistoryInsert()
	// Identity errors precede writes,
	// including partial Database DML. This is an Apex entry-point preflight;
	// internal callers keep the engine's row-failure handling.
	if checkApexIdentity {
		var updateIDs map[string]bool
		if op == "update" && len(records) > 1 {
			updateIDs = make(map[string]bool, len(records))
		}
		for i, record := range records {
			// A record without an Id reports its list position (dml_envelope_other
			// del_noid_row1 and undel_noid_row1 rows).
			if record.ID == "" && op == "delete" {
				return nil, vm.missingDeleteIDError(i, resolvedMode)
			}
			if record.ID == "" && op == "undelete" {
				return nil, newExceptionError("System.StringException", "Invalid id at index "+strconv.Itoa(i)+": null")
			}
			if updateIDs != nil && record.ID != "" {
				key := canonicalIDMapKey(string(record.ID))
				if updateIDs[key] {
					return nil, newExceptionError("System.ListException", "Duplicate id in list: "+string(record.ID))
				}
				updateIDs[key] = true
			}
		}
	}
	// Generated direct relationships belong to the Contact's save. Like
	// partial-trigger retry rows, they do not count as a separate DML
	// statement or additional DML rows in Apex.
	chargedAtEntry := options.ApexSetupInsertRowsRefused && !nestedPass
	topLevelDML := !nestedPass && !chargedAtEntry && !options.GeneratedContactRelation
	chargeLimits := topLevelDML && !options.UnmeteredImmediateInsert
	if chargeLimits && !options.FlowStatementPaid() {
		if err := vm.incrementLimit("dmlStatements", 1); err != nil {
			return nil, err
		}
	} else if topLevelDML {
		// Immediate inserts leave pending work even when they consume no DML limits.
		vm.markCalloutPendingWork()
	}
	// Rows rejected by partial field checks still count toward this call. Rows
	// a delete cascades to do not (cascade_undelete/org.tsv).
	dmlRows := len(records) + rejectedRows
	if chargeLimits && !options.FlowPartPaid() {
		if err := vm.incrementLimit("dmlRows", dmlRows+options.FlowRepeatedRows()); err != nil {
			return nil, err
		}
	}
	// Chunk and retry passes still charge their own CPU work.
	if !chargedAtEntry {
		if err := vm.incrementLimit("cpuTime", dmlRows); err != nil {
			return nil, err
		}
	}
	if vm.testContext != nil && vm.testContext.ReadOnlyApplication {
		// Owned source-61/62/67 rows: maintenance rejects writes before
		// mutation; partial DML retains each supplied record identity.
		const message = "Updates can’t be made during maintenance. Try again when maintenance is complete."
		failures := make([]dml.Result, len(records))
		for i, record := range records {
			failures[i] = dml.Result{ID: record.ID, Error: message, StatusCode: readOnlyApplicationDMLStatus}
		}
		if allOrNone {
			identity := ""
			if records[0].ID != "" {
				identity = " with id " + apexIDTo18(string(records[0].ID))
			}
			return nil, newExceptionError("System.InvalidReadOnlyUserDmlException", fmt.Sprintf("%s failed. First exception on row 0%s; first error: %s, %s: []", strings.ToUpper(op[:1])+op[1:], identity, readOnlyApplicationDMLStatus, message))
		}
		return failures, nil
	}
	// Filter once, after charging the submitted list. Restore result
	// positions before writing IDs back to the caller's original targets.
	var setupRowRuns map[*Value]int
	if rowFailures == nil && checkApexIdentity && op == "delete" && !allOrNone && !options.ExplicitUserMode {
		rowFailures = vm.inactiveUserDeleteFailures(value)
	}
	if rowFailures != nil {
		if options.ApexSetupInsertRowsRefused {
			setupRowRuns = setupInsertRowRuns(targets, rowFailures)
		}
		pass.sources = pass.sources.survivors(rowFailures, "preflight", &pass.failures)
		records, _, targets = filterDMLInputs(records, nil, targets, rowFailures)
		pass.operationSize = len(records)
		if len(records) == 0 {
			return rowFailures, nil
		}
		defer func() {
			if outErr == nil {
				out = mergeDMLResults(rowFailures, out)
			}
		}()
	}
	// The captured assignment remains effective for this access check when a
	// later setup DML attempt fails without changing the org.
	previousAdminSet := vm.mixedDML.newAdminPermissionSetID
	if previousAdminSet != "" && op == "insert" && value.Kind == ValueObject && len(records) == 1 && strings.EqualFold(records[0].Object, "PermissionSet") && len(explicitSObjectFieldNamesInInsertionOrder(value)) == 0 {
		defer func() {
			if outErr != nil || !hasDMLSuccess(out) {
				vm.mixedDML.newAdminPermissionSetID = previousAdminSet
			}
		}()
	}
	if err := vm.checkMixedDML(op, records); err != nil {
		if allOrNone {
			return nil, err
		}
		// Partial Database DML rejects conflicting rows while retaining
		// compatible setup/non-setup rows and their original result positions.
		failures := make([]dml.Result, len(records))
		for i, record := range records {
			if err := vm.checkMixedDML(op, []storage.Record{record}); err != nil {
				failures[i] = mixedDMLRowFailure(record, err)
				// standard_custom_field_admin/org.tsv (pA_dbif and pB_dbif):
				// at APIs 50–66 the administrator's partial scalar Account insert
				// reports only the mixed-DML detail after a permission-set assignment.
				if op == "insert" && value.Kind == ValueObject && len(records) == 1 && len(targets) == 1 && targets[0] != nil &&
					vm.testContext != nil && vm.testContext.RunAsDepth == 0 &&
					(apexversion.Range{Since: 50, Until: 67}).Allows(vm.currentSourceExecutionPolicy().APIVersion) &&
					strings.EqualFold(vm.mixedDML.setupObject, "PermissionSetAssignment") &&
					vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" && vm.scopedRowCheckCaptured(*targets[0]) {
					message := failures[i].Error
					prefix := "Insert failed. First exception on row 0; first error: MIXED_DML_OPERATION, "
					if strings.HasPrefix(message, prefix) && strings.HasSuffix(message, ": []") {
						failures[i].Error = strings.TrimSuffix(strings.TrimPrefix(message, prefix), ": []")
					}
				}
				// Native PsrMixedTest.mixedDatabaseInsertLast (permset_in_test
				// residuals, API 62.0): a partial list insert whose assignment row
				// follows a non-setup row reports the row error without the
				// exception wrapper, as the scalar case above does.
				assignmentRow := len(records) > 1 && i > 0 && strings.EqualFold(record.Object, "PermissionSetAssignment") &&
					vm.testContext != nil && vm.testContext.RunAsDepth == 0 && vm.currentSourceExecutionPolicy().APIVersion == "62.0"
				// g2p_setup_insert B005/B006/B010 capture the same row detail
				// for a PermissionSet after Account DML in anonymous Apex.
				permissionSetRow := vm.inTopLevelAnonymousSource() && strings.EqualFold(record.Object, "PermissionSet") &&
					strings.EqualFold(vm.mixedDML.nonSetupObject, "Account") &&
					(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion)
				if op == "insert" && value.Kind == ValueList && (assignmentRow || permissionSetRow) {
					prefix := "Insert failed. First exception on row 0; first error: MIXED_DML_OPERATION, "
					if message := failures[i].Error; strings.HasPrefix(message, prefix) && strings.HasSuffix(message, ": []") {
						failures[i].Error = strings.TrimSuffix(strings.TrimPrefix(message, prefix), ": []")
					}
				}
			}
		}
		if hasDMLFailures(failures) {
			pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				if outErr == nil {
					out = mergeDMLResults(failures, out)
				}
			}()
		}
	}
	// Partial user-mode DML fails only the rows whose fields are denied; the
	// all-or-none routes raised the statement exception before this point.
	if resolvedMode == "USER_MODE" && !allOrNone && len(targets) == len(records) && (op == "insert" || op == "update" || op == "upsert") {
		// Only the captured scoped shape (one Account insert) checks its rows
		// with the scope; other partial calls keep the unscoped row check.
		rowScope := ""
		if op == "insert" && options.UserModePermissionSetID != "" && options.ExplicitUserModePartialRecord && len(targets) == 1 && targets[0] != nil && vm.scopedRowCheckCaptured(*targets[0]) {
			rowScope = options.UserModePermissionSetID
		}
		savedExplicit, savedPartial, savedSingle := vm.explicitUserModeAccess, vm.explicitUserModePartialRecord, vm.userModeSingleRecord
		vm.explicitUserModeAccess, vm.explicitUserModePartialRecord, vm.userModeSingleRecord = options.ExplicitUserMode, options.ExplicitUserModePartialRecord, options.ExplicitUserModePartialRecord
		failures := vm.userModeDMLFieldFailures(op, targets, rowScope, options.UserModePermissionSetID != "", externalIDField)
		vm.explicitUserModeAccess, vm.explicitUserModePartialRecord, vm.userModeSingleRecord = savedExplicit, savedPartial, savedSingle
		if hasDMLFailures(failures) {
			pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				if outErr == nil {
					out = mergeDMLResults(failures, out)
				}
			}()
		}
	}
	// A hidden duplicate leaves one parent. Like a single match, it is in the
	// record before the checks of the lookup's own value and access.
	if checkRecordAccess && parents.ambiguous {
		parents.reader = vm.currentUserID()
		if err := parents.settleHiddenParents(records, targets); err != nil {
			return nil, err
		}
	}
	if reparentFailures, err := vm.masterDetailReparentFailures(op, records, targets, allOrNone, resolvedMode); err != nil {
		return nil, err
	} else if hasDMLFailures(reparentFailures) {
		if allOrNone {
			return reparentFailures, nil
		}
		pass.sources = pass.sources.survivors(reparentFailures, "preflight", &pass.failures)
		records, _, targets = filterDMLInputs(records, nil, targets, reparentFailures)
		if len(records) == 0 {
			return reparentFailures, nil
		}
		defer func() {
			if outErr == nil {
				out = mergeDMLResults(reparentFailures, out)
			}
		}()
	}
	checkShareCreate := resolvedMode == "USER_MODE" && op == "upsert" && recordsIncludeObject(records, "CaseShare")
	if checkRecordAccess && (op == "insert" || op == "update" || op == "delete" || op == "undelete" || op == "upsert") || checkShareCreate {
		endCaseShares, endRecordAccess := vm.beginCaseShareLookup(), vm.beginRecordAccessPass()
		endShareLookup := func() { endCaseShares(); endRecordAccess() }
		failures := make([]dml.Result, len(records))
		userID := vm.currentUserID()
		noted := false // An exception is that of its first refused row.
		for i, record := range records {
			kind, id := op, record.ID
			if op == "upsert" {
				action, existing, err := vm.classifyUpsert(record, externalIDField)
				if err != nil {
					endShareLookup()
					return nil, err
				}
				kind, id = action, existing.ID
			}
			if kind == "insert" {
				// NATIVE owner_rules_more/org.tsv:74-105. An unmatched upsert
				// creates a row and needs the same access to its parents.
				// An upsert of a share still uses its own authority check.
				checkParents := checkRecordAccess && (op == "insert" || !storage.IsGeneratedShareObject(vm.Org.Objects[record.Object].Definition))
				// v0.5.4 checked a junction of Automated Process on insert only.
				// Before 50.0 only an insert asks, as in 0.5.4.
				junctionMode := resolvedMode == "USER_MODE" && (op == "insert" || vm.newRefusals() && !vm.actingAsAutomatedProcess())
				referenceDenied := checkParents && vm.insertReferenceDenied(record, userID, junctionMode)
				if referenceDenied || resolvedMode == "USER_MODE" && vm.manualCaseShareCreateDenied(record, userID) {
					if referenceDenied && !(allOrNone && noted) {
						noted = true
						vm.noteReferenceRefusal(record, storage.Record{}, userID, allOrNone)
					}
					failures[i] = dml.Result{StatusCode: "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", Error: "insufficient access rights on cross-reference id", UpsertCreated: op == "upsert"}
				}
				continue
			}
			if !checkRecordAccess {
				continue
			}
			stored, found := vm.findOrgRecord(record.Object, id)
			if !found {
				continue
			}
			junctionWritable := false
			if resolvedMode == "USER_MODE" && kind == "update" && (op == "update" || vm.newRefusals() && !vm.actingAsAutomatedProcess()) {
				allowed, junction := vm.updateReferenceAccess(stored, record, userID)
				if !allowed {
					if !(allOrNone && noted) {
						noted = true
						vm.noteReferenceRefusal(record, stored, userID, allOrNone)
					}
					failures[i] = crossReferenceUpdateDenial(stored.ID, allOrNone)
					continue
				}
				// Readable masters allow the edit.
				junctionWritable = junction && op == "update"
			}
			if op == "undelete" && options.UserModePermissionSetID == "" && vm.caseUndeleteUsesRowAccess(stored) {
				failures[i] = vm.caseUndeleteRowFailure(stored, userID, resolvedMode)
				continue
			}
			allowed := junctionWritable || vm.currentUserCanWriteRecord(record.Object, stored, userID, op)
			if op == "update" || op == "upsert" {
				allowed = vm.ownerChangeAllowed(stored, record, userID, resolvedMode, allowed)
				if allowed && vm.lookupReferenceDenied(record, stored, userID) {
					if !(allOrNone && noted) {
						noted = true
						vm.noteReferenceRefusal(record, stored, userID, allOrNone)
					}
					failures[i] = crossReferenceUpdateDenial(stored.ID, allOrNone)
					continue
				}
			}
			if !allowed {
				if !(allOrNone && noted) {
					noted = true
					vm.noteRecordRefusal(op, stored, userID, allOrNone)
				}
				code := "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"
				if op == "delete" || options.UpdateSharingReadOnly &&
					(vm.persistedUpdateUsesReadOnlyStatus(stored) || options.ExplicitUserMode && vm.deployedCaseUpdateHidden(stored)) {
					code = "INSUFFICIENT_ACCESS_OR_READONLY"
				}
				message := "insufficient access rights on record"
				if text, ok := vm.runAsSharingDenialText(op, record.Object, stored.ID); ok {
					message = text
				}
				failures[i] = dml.Result{ID: record.ID, Error: message, StatusCode: code}
			}
		}
		endShareLookup()
		if hasDMLFailures(failures) {
			// Flow charges the submitted collection. Only allowed rows reach
			// triggers, and they save before the interview reports the denial.
			// NATIVE flow_save_boundaries/org.tsv:18-23,30-35,42-47.
			if allOrNone && !options.FlowRecordAccess() {
				return failures, nil
			}
			pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				if outErr == nil {
					out = mergeDMLResults(failures, out)
				}
			}()
		}
	}
	// Apply record sharing before checking related Contact ownership.
	if op == "update" {
		failures, err := vm.partnerAccountActivationFailures(records)
		if err != nil {
			return nil, err
		}
		if hasDMLFailures(failures) {
			if allOrNone {
				return failures, nil
			}
			pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				if outErr == nil {
					out = mergeDMLResults(failures, out)
				}
			}()
		}
	}
	// Ordinary inserts and Id-less default upserts share the captured recipient
	// rejection. Updates and external-key upserts retain their existing paths.
	if op == "insert" || op == "upsert" && externalIDField == "" {
		failures, err := vm.emailRecipientInsertFailures(op, resolvedMode, records, options.AllowFieldTruncation, op == "insert" && allOrNone)
		if err != nil {
			return nil, err
		}
		if hasDMLFailures(failures) {
			if allOrNone {
				return failures, nil
			}
			pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				if outErr == nil {
					out = mergeDMLResults(failures, out)
				}
			}()
		}
	}
	attachedEmailHeader := false
	if op == "insert" {
		for _, target := range targets {
			if target == nil || target.Kind != ValueObject {
				continue
			}
			if value, ok := target.Fields[sobjectDMLOptionsField]; ok && isDatabaseDMLOptionsValue(value) && databaseDMLOptionConfigured(value, "EmailHeader", true) {
				attachedEmailHeader = true
				break
			}
		}
	}
	// Preserve the existing all-or-none identity error ordering for mixed-invalid
	// batches; the native Account field rows do not cover this combination.
	// Native field captures do not cover DML nested in a before-update trigger.
	// Keep all such calls on the prior path, including self-reference checks.
	deferAccountFields := len(vm.beforeUpdateFrames) != 0
	if allOrNone && (op == "insert" || op == "update" || (op == "upsert" && (externalIDField == "" || strings.EqualFold(externalIDField, "Id")))) {
		for _, record := range records {
			if vm.accountPreflightInvalidIdentity(op, record, externalIDField) {
				deferAccountFields = true
				break
			}
		}
	}
	if allOrNone && op == "upsert" && externalIDField != "" && !strings.EqualFold(externalIDField, "Id") {
		for i, record := range records {
			if !strings.EqualFold(record.Object, "Account") {
				deferAccountFields = true
				break
			}
			_, _, valid := vm.accountExternalUpsertExisting(record, externalIDField)
			if !valid || !vm.accountExternalPreflightEligible(records, i, externalIDField) {
				deferAccountFields = true
				break
			}
		}
	}
	// Both errors on the same candidate have no native ordering row. Leave
	// the entire batch on the prior path rather than guessing their priority.
	var nameFailures, emailFailures []dml.Result
	if !deferAccountFields {
		nameFailures = vm.preflightBusinessAccountNameFailures(records, op, externalIDField)
		emailFailures = vm.preflightAccountPersonEmailFailures(records, op, externalIDField)
		if hasDMLFailures(nameFailures) && hasDMLFailures(emailFailures) {
			for i := range nameFailures {
				if !nameFailures[i].Success && nameFailures[i].Error != "" && !emailFailures[i].Success && emailFailures[i].Error != "" {
					deferAccountFields = true
					break
				}
			}
		}
	}
	if allOrNone && !deferAccountFields {
		if hasDMLFailures(nameFailures) && hasDMLFailures(emailFailures) {
			for i := range nameFailures {
				if nameFailures[i].Success && !emailFailures[i].Success && emailFailures[i].Error != "" {
					nameFailures[i] = emailFailures[i]
				}
			}
			return nameFailures, nil
		}
	}
	if failures := nameFailures; !deferAccountFields && hasDMLFailures(failures) {
		if allOrNone {
			return failures, nil
		}
		pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
		records, _, targets = filterDMLInputs(records, nil, targets, failures)
		if len(records) == 0 {
			return failures, nil
		}
		emailFailures = vm.preflightAccountPersonEmailFailures(records, op, externalIDField)
		defer func() {
			if outErr == nil {
				out = mergeDMLResults(failures, out)
			}
		}()
	}
	if failures := emailFailures; !deferAccountFields && hasDMLFailures(failures) {
		if allOrNone {
			return failures, nil
		}
		pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
		records, _, targets = filterDMLInputs(records, nil, targets, failures)
		if len(records) == 0 {
			return failures, nil
		}
		defer func() {
			if outErr == nil {
				out = mergeDMLResults(failures, out)
			}
		}()
	}
	if setupRowRuns != nil {
		if failures := vm.setupInsertParentKeyFailures(records, targets); failures != nil {
			pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				if outErr == nil {
					out = mergeDMLResults(failures, out)
				}
			}()
		}
	}
	assignmentUpdateTriggers := (op == "insert" || op == "update") && vm.hasAssignmentRuleUpdateTriggers(records, targets, options)
	insertList := op == "insert" && value.Kind == ValueList && checkApexIdentity
	partialInsertList := insertList && !allOrNone
	// PIRuns (API 62.0 and 67.0): a refused setup row closes the current
	// chunk. In an ordinary mixed list, a change of object closes the chunk.
	chunkEnds := setupInsertRowChunkEnds(targets, setupRowRuns)
	// NATIVE internal/apextest/testdata/conformance/parents_and_totals_rows/org.tsv TprMixT.queriedRecordAll, TprDuoT.acceptedStatement istest 50.0, 62.0, 67.0, 68.0
	if insertList && mixedObjects && !options.ApexSetupInsertRowsRefused {
		chunkEnds = typeRunEnds(records)
	}
	// Each run looks up its external Ids when it starts: it finds the rows of the
	// runs before it, and none of a later one. References by another field, which
	// no captured row covers, are resolved over the whole list as in v0.5.2.
	runsNameRows := false
	if setupRowRuns == nil && len(chunkEnds) > 1 {
		if vm.hasCrossRunInsertParentReference(records, targets, chunkEnds, false) {
			chunkEnds = nil
		} else {
			runsNameRows = vm.hasCrossRunInsertParentReference(records, targets, chunkEnds, true)
		}
	}
	const triggerBatchSize = dml.FlowSaveBatchSize
	// NATIVE flow_parent_counter/org.tsv:2-13. A flow-only save uses the
	// same chunks as a save with Apex triggers.
	// Grouped upserts already split every 200 inputs. Keep one statement
	// for their key checks, rollback and errors (upsert_order bigThrown).
	flowChunks := len(records) > triggerBatchSize && dml.HasRecordFlow(vm.Org.Objects[records[0].Object].Definition, op) &&
		(op != "upsert" || !vm.upsertSavesInGroups(records, options, mixedObjects))
	// An exchange of unique values between two such chunks saves as one, as
	// in v0.5.4. With triggers the chunks were already separate.
	if flowChunks && op != "insert" && !vm.hasTriggersForDML(op, records) && vm.exchangesUniqueAcrossBatches(records, triggerBatchSize) {
		flowChunks = false
	}
	// NATIVE mixed_save_runs mix and totals, dml_row_order types.
	if checkApexIdentity && mixedObjects && value.Kind == ValueList && (op == "update" || op == "delete") &&
		(op != "delete" || !vm.linkedDeleteInputs(records)) {
		chunkEnds = typeRunEnds(records)
	}
	if op == "delete" && value.Kind == ValueList && mixedObjects {
		if groups := vm.siblingDeleteGroups(records); len(groups) > 1 {
			ordered := make([]*Value, 0, len(records))
			slots := make([]int, 0, len(records))
			var ends []int
			for _, group := range groups {
				for _, i := range group {
					ordered = append(ordered, targets[i])
					slots = append(slots, pass.sources.slot(i))
				}
				ends = append(ends, len(ordered))
			}
			pass.sources = saveRows{slots: slots}
			pass.runs = dml.NewSaveRuns(vm.Org, op, records)
			rows, err := vm.applyTriggerDMLChunks(op, value, ordered, ends, len(records), allOrNone, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, pass)
			if err != nil {
				return nil, err
			}
			results := make([]dml.Result, len(records))
			at := 0
			for _, group := range groups {
				for _, i := range group {
					if at < len(rows) {
						results[i] = rows[at]
					}
					at++
				}
			}
			return results, nil
		}
	}
	triggerGroupLimit := 0
	byID := op == "update" || op == "delete"
	// NATIVE automation_and_chunk_replay/org.tsv:2-65. Use the actual
	// collection type. A typed list can be passed through List<SObject>.
	genericDelete := false
	if op == "delete" && value.Kind == ValueList && (len(records) > triggerBatchSize || len(chunkEnds) > 1) {
		element, _ := collectionElementType(runtimeObjectType(value))
		genericDelete = strings.EqualFold(element, "SObject")
	}
	if (len(records) > triggerBatchSize || len(chunkEnds) > 1) && (op == "insert" || op == "update" || genericDelete || op == "upsert" && flowChunks) {
		singleObject := recordsShareSingleObject(records)
		chunkSize := len(records)
		switch {
		case singleObject && !hasSuffixFold(records[0].Object, "__e") && !options.ApexLoadData:
			chunkSize = triggerBatchSize
		case singleObject:
			chunkEnds = nil
		case options.ApexSetupInsertRowsRefused && len(chunkEnds) == 0 && hasOversizedTriggerGroup(records, triggerBatchSize):
			// Refusal-separated runs are processed recursively. Within a
			// mixed run each ordinary object still has a 200-row batch limit.
			chunkEnds = typeRunEnds(records)
			if vm.hasCrossRunInsertParentReference(records, targets, chunkEnds, false) {
				// Resolve related rows in the same DML pass, capping the
				// per-object trigger lists in each phase instead.
				chunkEnds = nil
				triggerGroupLimit = triggerBatchSize
			}
		}
		if (len(records) > chunkSize || len(chunkEnds) > 1) &&
			(runsNameRows || singleObject && flowChunks || vm.hasTriggersForDML(op, records) || assignmentUpdateTriggers || vm.summaryParentsMayRefuse(op, records) ||
				len(chunkEnds) > 1 && op == "update" && vm.hasAutomationForDML(records) ||
				len(chunkEnds) > 2 && mixedObjects && dml.HasSeparatedKeys(vm.Org, records)) {
			if pass.runs == nil && (op == "delete" || len(chunkEnds) > 1 && setupRowRuns == nil && !options.ApexSetupInsertRowsRefused) {
				pass.runs = dml.NewSaveRuns(vm.Org, op, records)
			}
			return vm.applyTriggerDMLChunks(op, value, targets, chunkEnds, chunkSize, allOrNone, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, pass)
		}
	}
	var upsertFailures []dml.Result
	if checkApexIdentity && (op == "insert" || op == "update" || op == "upsert") {
		failures, err := parents.parentRecordFailures(op, records, targets, allOrNone, options)
		if err != nil {
			return nil, err
		}
		if op == "upsert" && externalIDField != "" {
			// Keep the original positions and group boundaries through key validation.
			upsertFailures = failures
		} else if failures != nil {
			if allOrNone {
				return failures, nil
			}
			pass.sources = pass.sources.survivors(failures, "preflight", &pass.failures)
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				if outErr == nil {
					out = mergeDMLResults(failures, out)
				}
			}()
		}
	}
	if op == "upsert" {
		upsertInput := Null
		if !allOrNone && value.Kind == ValueList && (vm.hasAutomationForDML(records) || vm.managesDirectContactRelations(records) || vm.summaryParentsMayRefuse(op, records)) {
			upsertInput = copyDMLInput(value, targets)
		}
		// Only a homogeneous list upsert by Id has trigger heap rows.
		var listType string
		if pass.apexListType != "" && allOrNone && externalIDField == "" && vm.dmlEntryKind == dmlEntryStatement && vm.testExecutionEntry != nil {
			listType = pass.apexListType
			for _, record := range records {
				if (record.ID == "") != (records[0].ID == "") {
					listType = ""
					break
				}
			}
		}
		upserted, err := vm.applyUpsertDML(parents, records, targets, upsertFailures, allOrNone, mixedObjects, externalIDField, listType, options, result)
		var retry *processUpsertRetry
		if errors.As(err, &retry) && upsertInput.Kind == ValueList {
			return vm.retryProcessUpsert(upsertInput, retry.results, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, pass.attempt)
		}
		if errors.As(err, &retry) {
			return retry.results, nil
		}
		return upserted, err
	}
	// A parent whose roll-up changes can refuse its rows.
	sources := pass.sources
	parentsRefuse := vm.summaryParentsMayRefuse(op, records)
	contactRelations := (op == "insert" || op == "update") && vm.managesDirectContactRelations(records)
	var triggerInput Value
	partialTriggers := !allOrNone && (vm.hasTriggerForDML(triggerTimingBefore, op, records) || vm.hasAfterTriggerForDML(op, records) || assignmentUpdateTriggers || parentsRefuse || contactRelations)
	// An after-save Flow or process can fail single rows of a partial save
	// (processFailureDMLResults); the survivors are then retried from this
	// snapshot, so it is needed even when the object has no Apex triggers.
	if partialTriggers || (!allOrNone && (op == "insert" || op == "update" || op == "upsert") && vm.hasAutomationForDML(records)) {
		// Access-denied rows have already been removed; identity and trigger
		// failures below retain positions within this private input snapshot.
		triggerInput = copyDMLInput(value, targets)
	}
	appendTraceLazy(result, "apex.dml."+op, "apex.dml", func() map[string]any {
		return vm.traceDMLArgs(op, records, len(records))
	})
	if op == "insert" {
		vm.filterSObjectAuditDMLFields(records, targets)
		vm.filterJSONInsertCreationTimestamp(records, targets, resolvedMode)
		vm.filterJSONInsertLastActivityDate(records, targets)
		if options.GeneratedContactRelation {
			for i := range records {
				records[i].Fields["IsDirect"] = storage.BooleanValue(true)
			}
		}
		vm.applySObjectFieldDefaults(records, options.ApexRecordTypeInsertMode)
		if options.SavedLetterheadAPI != "" {
			for i, target := range targets {
				records[i].MarkSavedLoadedConstructor(savedLoadedOrigin(target))
			}
		}
		vm.applyBeforeDMLDerivedFields(records)
	} else if op == "update" {
		vm.filterSObjectAuditDMLFields(records, targets)
		vm.filterJSONUpdateCreationTimestamp(records, targets, resolvedMode)
		if options.GeneratedContactRelation {
			// Ordinary Apex updates filter platform-owned fields during
			// value conversion. The relationship phases own this write.
			for i, target := range targets {
				if direct := target.Fields["IsDirect"]; direct.Kind == ValueBool {
					records[i].Fields["IsDirect"] = storage.BooleanValue(direct.Bool)
				}
			}
		}
	}
	before, err := vm.oldRecords(op, records)
	if err != nil {
		return nil, err
	}
	var beforeFailures []dml.Result
	var currentFailures []dml.Result
	if op == "update" || op == "insert" || op == "delete" {
		var identityFailures []dml.Result
		if op == "update" {
			vm.filterQueriedInactivePartnerFlags(records, before, targets)
			identityFailures = vm.preflightUpdateIdentityFailures(records)
			identityFailures = preflightChildLookupAliasUpdates(records, targets, identityFailures)
		} else if op == "insert" {
			for i, record := range records {
				if identityFailures != nil {
					identityFailures[i] = dml.Result{Success: true}
				}
				var failure dml.Result
				if record.ID != "" {
					id := string(record.ID)
					if checkApexIdentity && record.ID.HasInvalidChecksum() {
						failure = dmlFailure(record.ID, "malformed id: "+id, "MALFORMED_ID", []string{"Id"})
					} else {
						// R148/R192: rolling back storage does not clear an Apex Id.
						failure = dmlFailure(record.ID, "cannot specify Id in an insert call", "INVALID_FIELD_FOR_INSERT_UPDATE", []string{"Id"})
					}
				} else if resolvedMode == "USER_MODE" {
					failure = vm.queriedChildInsertFailure(record, targets[i])
				}
				if failure.Error != "" {
					if identityFailures == nil {
						identityFailures = make([]dml.Result, len(records))
						for j := 0; j < i; j++ {
							identityFailures[j] = dml.Result{Success: true}
						}
					}
					identityFailures[i] = failure
				}
			}
		}
		if op == "insert" && checkRecordAccess && recordsIncludeObject(records, "GroupMember") {
			identityFailures = vm.groupMemberInsertAccessFailures(records, identityFailures)
		}
		if op == "insert" && allOrNone && value.Kind == ValueObject && !vm.currentTrigger {
			identityFailures = vm.scaleZeroNumberInsertFailures(records, targets, identityFailures)
		}
		identityFailures = vm.preflightTriggerSelfReferenceFailures(op, records, identityFailures)
		// These input errors keep a row out of the trigger lists, without
		// ending the other rows' turn or asking for a retry.
		// NATIVE dml_row_order/org.tsv odd, refuse_text.
		if op == "delete" || (op == "update" || op == "insert") && vm.newRefusals() && !options.AllowFieldTruncation && (vm.hasTriggerForDML(triggerTimingBefore, op, records) || vm.hasAfterTriggerForDML(op, records)) {
			for i, record := range records {
				if len(identityFailures) > 0 && identityFailures[i].Error != "" {
					continue
				}
				var failure dml.Result
				if op == "delete" && before[i].System.IsDeleted && !storage.KeepsNoDeletedRow(before[i].Object) {
					failure = dmlFailure(record.ID, "entity is deleted", "ENTITY_IS_DELETED", nil)
				} else if op != "delete" {
					if i >= len(targets) || targets[i] == nil {
						continue
					}
					if _, attached := targets[i].Fields[sobjectDMLOptionsField]; attached {
						continue
					}
					object := record.Object
					if op == "update" {
						object = before[i].Object
					}
					failure = dml.GivenValueFailure(vm.Org, object, record, vm.shortNumberRefusal())
				}
				if failure.Error == "" {
					continue
				}
				if identityFailures == nil {
					identityFailures = make([]dml.Result, len(records))
					for j, r := range records {
						identityFailures[j] = dml.Result{Success: true, ID: r.ID}
					}
				}
				identityFailures[i] = failure
			}
		}
		if hasDMLFailures(identityFailures) {
			appendDMLResultTrace(result, op, records, identityFailures)
			if allOrNone && slices.ContainsFunc(identityFailures, func(row dml.Result) bool {
				return row.Error != "" && !dml.RefusesGivenValue(row) && (op == "insert" || row.StatusCode != "ENTITY_IS_DELETED" && row.StatusCode != "MISSING_ARGUMENT")
			}) {
				return identityFailures, nil
			}
			sources = sources.survivors(identityFailures, "identity", &pass.failures)
			records, before, targets = filterDMLInputs(records, before, targets, identityFailures)
			if len(records) == 0 {
				return identityFailures, nil
			}
			beforeFailures = identityFailures
		}
	}
	// Salesforce rejects explicit null custom checkboxes before before-save
	// record-triggered flows. Preserve the original positions for partial DML.
	if op == "insert" {
		var checkboxFailures []dml.Result
		for i, record := range records {
			if failure, invalid := dml.BeforeSaveCheckboxNullFailure(vm.Org, record); invalid {
				if checkboxFailures == nil {
					checkboxFailures = make([]dml.Result, len(records))
					for j := 0; j < i; j++ {
						checkboxFailures[j] = dml.Result{Success: true}
					}
				}
				checkboxFailures[i] = failure
			} else if checkboxFailures != nil {
				checkboxFailures[i] = dml.Result{Success: true}
			}
		}
		if hasDMLFailures(checkboxFailures) {
			if allOrNone {
				return nil, statementDMLException(op, checkboxFailures, vm.dmlExceptionObjectTypes(value))
			}
			sources = sources.survivors(checkboxFailures, "input", &pass.failures)
			records, before, targets = filterDMLInputs(records, before, targets, checkboxFailures)
			if len(beforeFailures) > 0 {
				beforeFailures = mergeDMLResults(beforeFailures, checkboxFailures)
			} else {
				beforeFailures = checkboxFailures
			}
			if len(records) == 0 {
				return beforeFailures, nil
			}
		}
	}
	var rollback *dml.SaveAttempt
	rollbackReady := false
	ensureRollback := func(forceSnapshot bool) {
		if rollbackReady {
			return
		}
		rollback = vm.beginDMLRollbackPoint(true, forceSnapshot)
		rollbackReady = true
	}
	restoreRollback := func() error {
		return vm.restoreSaveAttempt(rollback)
	}
	defer func() {
		if rollbackReady {
			vm.finishDMLRollbackPoint(rollback)
		}
	}()
	if allOrNone && hasDMLFailures(beforeFailures) || contactRelations || parentsRefuse || vm.hasSummarySideEffectsForDML(records) || vm.hasAutomationForDML(records) || vm.needsEarlyDMLRollbackSnapshot(op, records, allOrNone) || vm.hasTriggerForDML(triggerTimingBefore, op, records) || vm.hasAfterTriggerForDML(op, records) || assignmentUpdateTriggers || (op == "insert" && (hasStoredInsertDerivedFields(records) || options.CaptureAutoResponseEmail || attachedEmailHeader)) {
		// An unhandled trigger failure, on these records or on a roll-up
		// parent, rolls back its DML even when Database allOrNone is false.
		ensureRollback(false)
	}
	if op == "insert" && recordsIncludeObject(records, "MessagingChannel") {
		// A platform fault rolls back the statement even for partial inserts.
		ensureRollback(false)
	}
	triggerRowFailure := false
	flowRefused := false // A flow before the save refused a row.
	var omissions flowOmissions
	note := func(i int, part string) { omissions.note(sources.slot(i), part) }
	originalUpdateRecords := records
	beforeTriggerRecords := records
	if op == "update" {
		vm.normalizeBeforeUpdateTriggerText(records, targets)
		beforeTriggerRecords = vm.hydrateUpdateTriggerRecords(records, before)
	}
	if op == "insert" || op == "update" {
		vm.normalizeBeforeDMLEmailFields(beforeTriggerRecords)
		vm.applyBeforeDMLDerivedFields(beforeTriggerRecords)
		if op == "insert" && !allOrNone && len(beforeTriggerRecords) > 1 && vm.hasBeforeSaveFlowForDML(beforeTriggerRecords) {
			flowEngine := vm.newDeferredAutomationDMLEngine(result)
			flowEngine.FlowSources = len(beforeTriggerRecords)
			flowEngine.Options.AllowFieldTruncation = options.AllowFieldTruncation
			flowFailures := make([]dml.Result, len(beforeTriggerRecords))
			for i := range beforeTriggerRecords {
				flowFailures[i].Success = true
			}
			for i := 0; i < len(beforeTriggerRecords); i++ {
				rowRollback := vm.beginDMLRollbackPoint(true, false)
				part, flowErr := flowEngine.BeforeSaveFlow(&beforeTriggerRecords[i])
				note(i, part)
				if flowErr == nil {
					vm.finishDMLRollbackPoint(rowRollback)
					continue
				}
				failure, custom := dml.FlowCustomErrorFailureResult(flowErr)
				if !custom {
					rowRollback.Keep() // The whole statement is about to roll back.
					if rollbackErr := restoreRollback(); rollbackErr != nil {
						return nil, rollbackErr
					}
					return nil, flowErr
				}
				if rollbackErr := vm.restoreSaveAttempt(rowRollback); rollbackErr != nil {
					return nil, rollbackErr
				}
				flowFailures[i] = failure
				if dml.FlowRefusesWholeSave(flowErr) {
					i = refuseSaveBatch(flowFailures, i, failure)
				}
			}
			if hasDMLFailures(flowFailures) {
				flowRefused = vm.newRefusals()
				sources = sources.survivors(flowFailures, "before flow", &pass.failures)
				records, before, targets = filterDMLInputs(beforeTriggerRecords, before, targets, flowFailures)
				beforeTriggerRecords = records
				if len(beforeFailures) > 0 {
					beforeFailures = mergeDMLResults(beforeFailures, flowFailures)
				} else {
					beforeFailures = flowFailures
				}
				if len(records) == 0 {
					return beforeFailures, nil
				}
			}
		} else if options.NestedFlowBatch() {
			engine := vm.newDeferredAutomationDMLEngine(result)
			for i, row := range beforeTriggerRecords {
				note(i, engine.SkippedBeforeFlow(row))
			}
		} else if vm.newRefusals() {
			flowFailures, err := vm.beforeSaveFlowRefusals(beforeTriggerRecords, op == "update", options.AllowFieldTruncation, result, note)
			if err != nil {
				ensureRollback(false)
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
				return nil, err
			}
			if hasDMLFailures(flowFailures) {
				ensureRollback(false)
				flowRefused = true
				sources = sources.survivors(flowFailures, "before flow", &pass.failures)
				given := records
				records, _, _ = filterDMLInputs(given, nil, nil, flowFailures)
				beforeTriggerRecords, before, targets = filterDMLInputs(beforeTriggerRecords, before, targets, flowFailures)
				if op == "insert" {
					records = beforeTriggerRecords
				}
				originalUpdateRecords = records
				if len(beforeFailures) > 0 {
					beforeFailures = mergeDMLResults(beforeFailures, flowFailures)
				} else {
					beforeFailures = flowFailures
				}
				if len(records) == 0 {
					return beforeFailures, restoreRollback()
				}
			}
		} else {
			// Apex saved before API 50 keeps the answers of v0.5.4.
			if err := vm.applyBeforeSaveFlows(beforeTriggerRecords, result, note); err != nil {
				ensureRollback(false)
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
				if len(records) == 1 {
					failure, custom := dml.FlowCustomErrorFailureResult(err)
					// A field-level Custom Error on Database.update(record, false)
					// returns a failed SaveResult after the update rolls back.
					partialFieldUpdate := op == "update" && !allOrNone && value.Kind == ValueObject && len(failure.Fields) != 0
					if custom && (op == "insert" || partialFieldUpdate) {
						if partialFieldUpdate {
							failure.ID = records[0].ID
						}
						if allOrNone {
							return nil, statementDMLException(op, []dml.Result{failure}, vm.dmlExceptionObjectTypes(value))
						}
						if hasDMLFailures(beforeFailures) {
							return mergeDMLResults(beforeFailures, []dml.Result{failure}), nil
						}
						return []dml.Result{failure}, nil
					}
				}
				return nil, err
			}
		}
		vm.applyBeforeDMLDerivedFields(beforeTriggerRecords)
		vm.normalizeBeforeDMLMultiPicklistFields(beforeTriggerRecords)
	}
	flowsFirst, beforeTriggerOld := false, before
	if flowEngine := vm.flowsBeforeDeleteTriggers(op, records, result); flowEngine != nil && !pass.engineFlows {
		flowsFirst = true
		ensureRollback(false)
		if pass.runs == nil {
			pass.runs = &dml.SaveRuns{}
		}
		end, runs := vm.beginFlowAttempt(result), pass.runs
		pass.deletes = &deleteAttempt{end: func(keep bool) { runs.ForgetDeleteFlows(); end(keep) }}
		defer pass.deletes.finish(false)
		flowEngine.Options = options
		flowEngine.Options.ApexSourceAPIVersion = vm.currentSourceExecutionPolicy().APIVersion
		flowEngine.Options.AtomicDelete = allOrNone
		flowFailures, whole := flowEngine.RunDeleteFlows(records, pass.runs)
		if len(flowFailures) == 0 && !whole {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			pass.deletes.finish(false)
			pass.deletes, pass.engineFlows = nil, true
			return vm.applyDMLWithAccessPolicy(op, value, allOrNone, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, 0, pass)
		}
		if hasDMLFailures(flowFailures) {
			flowRefused = true
			appendDMLResultTrace(result, op, records, flowFailures)
			sources = sources.survivors(flowFailures, "before flow", &pass.failures)
			records, before, targets = filterDMLInputs(records, before, targets, flowFailures)
			beforeTriggerRecords = records
			if len(beforeFailures) > 0 {
				beforeFailures = mergeDMLResults(beforeFailures, flowFailures)
			} else {
				beforeFailures = flowFailures
			}
			if !allOrNone && !whole {
				return vm.retryPartialTriggerDML(op, triggerInput, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, beforeFailures, rollback, pass)
			}
			if len(records) == 0 || !whole {
				return beforeFailures, restoreRollback()
			}
		}
		// The before trigger sees what the flows made of the record, and the after
		// trigger the record from before them.
		// NATIVE delete_flow_order/org.tsv FoSelfTest istest 68.0.
		if beforeTriggerOld, err = vm.oldRecords(op, records); err != nil {
			return nil, err
		}
	}
	if op != "undelete" {
		triggerFailures, triggerRecords, triggerErr := vm.runTriggersByObject(triggerTimingBefore, op, beforeTriggerRecords, beforeTriggerOld, triggerGroupLimit, byID, pass.apexListType, result)
		triggerRowFailure = hasDMLFailures(triggerFailures)
		beforeTriggerRecords = triggerRecords
		err = triggerErr
		if err != nil {
			ensureRollback(false)
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			if failure, ok := invocableFlowCallerTriggerDMLResult(op, allOrNone, records, err); ok {
				if allOrNone {
					return nil, statementDMLException(op, []dml.Result{failure}, vm.dmlExceptionObjectTypes(value))
				}
				return []dml.Result{failure}, nil
			}
			return vm.triggerDMLFailure(op, allOrNone && !options.GeneratedContactRelation, records, beforeFailures, value, pass.rowOffset, err)
		}
		if op != "delete" {
			if op == "insert" || op == "update" {
				vm.applyBeforeDMLDerivedFields(beforeTriggerRecords)
			}
			if op == "update" {
				preserveUpdateExplicitNulls(beforeTriggerRecords, originalUpdateRecords)
				for i := range beforeTriggerRecords {
					vm.markInheritedUserLocale(&beforeTriggerRecords[i], originalUpdateRecords[i], before[i], targets[i])
				}
				removeUnchangedHydratedDMLFields(beforeTriggerRecords, originalUpdateRecords, before)
			}
			records = beforeTriggerRecords
			if op == "insert" {
				vm.applyTestSObjectNameDefaults(records, true)
			}
		}
		if op == "insert" && (options.CaseContactEmail || attachedEmailHeader) {
			contactFailures := vm.caseContactEmailFailures(records, targets, options.CaseContactEmail)
			if hasDMLFailures(contactFailures) {
				if len(triggerFailures) == 0 {
					triggerFailures = contactFailures
				} else {
					mergeDMLFailuresInPlace(triggerFailures, contactFailures)
				}
				if partialTriggers {
					triggerRowFailure = true
				}
			}
		}
		currentFailures = triggerFailures
		if len(beforeFailures) > 0 {
			beforeFailures = mergeDMLResults(beforeFailures, triggerFailures)
		} else {
			beforeFailures = triggerFailures
		}
		targetFailures := dmlResultsFromTargets(records, targets)
		if hasDMLFailures(targetFailures) {
			if len(beforeFailures) > 0 {
				beforeFailures = mergeDMLResults(beforeFailures, targetFailures)
			} else {
				beforeFailures = targetFailures
			}
			if len(currentFailures) > 0 {
				currentFailures = mergeDMLResults(currentFailures, targetFailures)
			} else {
				currentFailures = targetFailures
			}
		}
	}
	// NATIVE dml_row_order/org.tsv and trigger_writes_to_saved_list/org.tsv.
	// A refusal ends that row's turn. The other rows finish before rollback.
	if hasDMLFailures(beforeFailures) {
		appendDMLResultTrace(result, op, records, beforeFailures)
		// Identity failures already filtered the original input. Only the
		// current trigger/target mask is indexed against these survivors;
		// beforeFailures retains original positions for the result merge.
		sources = sources.survivors(currentFailures, "before trigger", &pass.failures)
		records, before, targets = filterDMLInputs(records, before, targets, currentFailures)
		if len(records) == 0 {
			if (op == "delete" || pass.runs != nil) && pass.refusedBefore != nil {
				*pass.refusedBefore = true
			}
			if triggerRowFailure || allOrNone {
				if rollbackErr := vm.restoreRefusedRows(rollback, beforeFailures); rollbackErr != nil {
					return nil, rollbackErr
				}
			}
			return beforeFailures, nil
		}
	}
	if op == "insert" {
		if err := parents.resolveSameBatchParentRelationships(records, targets); err != nil {
			if allOrNone {
				ensureRollback(false)
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
			}
			return nil, err
		}
	}
	vm.stripTransientDMLDerivedFields(records)
	if err := vm.applyPerRecordDMLTargetOptions(op, records, targets); err != nil {
		return nil, err
	}
	engine := vm.newDeferredAutomationDMLEngine(result)
	engine.JoinSave(pass.partOf)
	if contactRelations {
		engine.PendingContactRelations = make(map[storage.ID]dml.ContactRelationChanges)
	}
	engine.Options = options
	engine.Options.ApexRecordTypeInsertProfile = vm.apexRecordTypeInsertProfile(options.ApexRecordTypeInsertMode)
	engine.Options.ApexSourceAPIVersion = vm.currentSourceExecutionPolicy().APIVersion
	engine.Options.AllowBatchUniqueValueSwap = allOrNone
	engine.Options.EnforceDuplicateRules = op == "insert" || op == "update" || op == "upsert"
	engine.Options.ShortNumberRefusal = vm.shortNumberRefusal()
	engine.PriorRecords = dmlPriorRecordsByID(before)
	if op == "update" && vm.inAfterUndeleteTrigger() {
		engine.Options.AllowUpdateDeleted = true
	}
	hasAfterTrigger := vm.hasAfterTriggerForDML(op, records)
	if (hasAfterTrigger || len(vm.Org.SummaryHolds) > 0) && vm.installContextDepth == 0 {
		// Native after-triggers read the parent roll-ups as they stood before
		// the statement (rollup_trigger_timing). A statement nested in an
		// enclosing hold joins it even without a trigger of its own, so its
		// change reaches the enclosing statement.
		engine.BeginSummaryHold(op, records)
		defer engine.DropSummaryHold()
	}
	var results []dml.Result
	switch op {
	case "insert":
		engine.Options.PartialSave = !allOrNone
		// A dynamically assigned saved reference is an insert input only on
		// the captured routes (savedReferenceInsertAPI).
		var inputs map[int]string
		if engine.Options.SavedReferenceAPI != "" {
			inputs = savedInsertReferenceInputs(targets)
		}
		results = engine.InsertRun(records, inputs, pass.runs)
	case "update":
		engine.Options.PartialSave = !allOrNone
		results = engine.UpdateRun(records, pass.runs)
	case "delete":
		engine.Options.AtomicDelete = allOrNone
		results = engine.DeleteRun(records, pass.runs)
	case "upsert":
		engine.Options.PartialSave = !allOrNone
		engine.Options.AllowApexIDLookupUpsert = true
		if externalIDField != "" {
			results = engine.UpsertWithExternalID(records, externalIDField)
		} else {
			results = engine.Upsert(records)
		}
	case "undelete":
		results = engine.Undelete(records)
	default:
		return nil, fmt.Errorf("unsupported DML operation %s", op)
	}
	if row, fault := dml.StatementPlatformFault(results); fault && (op == "insert" || row.FlowSystemFault()) {
		if err := restoreRollback(); err != nil {
			return nil, err
		}
		faultType := "RuntimeError"
		if named := row.PlatformFaultType(); named != "" {
			faultType = named
		}
		return nil, &RuntimeError{
			Type: faultType, Message: row.Error,
			PlatformFault: true, reportPlatformFaultType: !row.PlatformFaultMessageOnly(),
		}
	}
	if partialTriggers && !triggerRowFailure {
		for i, row := range results {
			if row.RetryPartialTriggers && len(vm.triggersForOperation(records[i].Object, triggerTimingBefore, op)) > 0 {
				triggerRowFailure = true
				break
			}
		}
	}
	if op == "insert" {
		for i, inserted := range records {
			if i < len(results) && results[i].Success {
				inserted.ID = results[i].ID
				vm.ensureUserRoleGroup(inserted)
			}
		}
	}
	if contactRelations {
		failed, err := vm.applyPendingContactRelations(&engine, op, results, allOrNone, result)
		if err != nil {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			return nil, err
		}
		triggerRowFailure = triggerRowFailure || failed
	}
	appendDMLResultTrace(result, op, records, results)
	omissions.resume(&engine, results, sources)
	engineResults := results
	afterSources := sources.survivors(engineResults, "write", &pass.failures)
	if hasDMLFailures(beforeFailures) {
		results = mergeDMLResults(beforeFailures, results)
	}
	// Validation can leave other rows of this object a turn.
	// Statement errors stop the batch.
	// NATIVE dml_row_order refuse_rule, parent_refusal wholeRuleUndelete and
	// save_ends apex_old and fb_old.
	if allOrNone && hasDMLFailures(engineResults) && (!recordsShareSingleObject(records) || !hasDMLSuccess(engineResults) || slices.ContainsFunc(engineResults, func(row dml.Result) bool {
		return !row.Success && row.StatusCode != "FIELD_CUSTOM_VALIDATION_EXCEPTION" && !dml.RefusesInactiveValue(row)
	})) {
		if rollbackErr := restoreRollback(); rollbackErr != nil {
			return nil, rollbackErr
		}
		// NATIVE mixed_run_checks/org.tsv:4,6-7. Even an empty run can
		// leave row errors while later objects finish their trigger cycles.
		if pass.runs != nil && pass.refusedBefore != nil && !slices.ContainsFunc(engineResults, func(row dml.Result) bool {
			return !row.Success && row.StatusCode != "FIELD_CUSTOM_VALIDATION_EXCEPTION" && row.StatusCode != "DUPLICATE_VALUE"
		}) {
			*pass.refusedBefore = true
		}
		return results, nil
	}
	if flowsFirst && !allOrNone && hasDMLFailures(engineResults) {
		// A row that the delete refuses ends the attempt before the after trigger
		// (NATIVE flow_refused_delete/org.tsv child_3_mid istest 50.0 62.0 67.0 68.0).
		engine.DropSummaryHold()
		return vm.retryPartialTriggerDML(op, triggerInput, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, results, rollback, pass)
	}
	if err := vm.applyStoredDMLDerivedFields(op, records, engineResults); err != nil {
		if rollbackErr := restoreRollback(); rollbackErr != nil {
			return nil, rollbackErr
		}
		return nil, err
	}
	afterInputRecords, afterInputBefore, afterInputResults := successfulDMLInputs(records, before, engineResults)
	// PIRuns and PIDefaultMixed (API 62.0 and 67.0): a validation failure
	// completes the first trigger cycle, then retries the surviving rows.
	// So does the insert of a flow (NATIVE flow_refused_delete_writes/org.tsv
	// log_bad_partial istest 50.0 62.0 67.0 68.0), as its update and delete do.
	partialFlowInsert := op == "insert" && !allOrNone && options.PartialFlowSave() && vm.newRefusals()
	retryEngineFailures := (partialInsertList || partialFlowInsert || options.ApexSetupInsertRowsRefused) && len(afterInputRecords) > 0 && hasDMLFailures(engineResults) &&
		(vm.hasTriggerForDML(triggerTimingBefore, op, beforeTriggerRecords) ||
			vm.installContextDepth == 0 && vm.hasAfterTriggerForDML(op, afterInputRecords))
	// A failed attempt normally ends with the detail triggers. A parent
	// trigger can add a refusal before the survivors retry.
	discard := func() ([]dml.Result, error) {
		engine.DropSummaryHold()
		if !allOrNone {
			return vm.retryPartialTriggerDML(op, triggerInput, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, results, rollback, pass)
		}
		if pass.refusedBefore != nil {
			*pass.refusedBefore = true
		}
		return results, vm.restoreRefusedRows(rollback, results)
	}
	// refuse ends the statement when its parents refuse rows of it or one of
	// their triggers throws.
	refuse := func(refusals *summaryRefusals, err error) ([]dml.Result, error) {
		if err != nil {
			if thrown := summaryTriggerException(err); thrown != nil {
				saved, _, _ := successfulDMLInputs(records, before, engineResults)
				failures, err := vm.triggerDMLFailure(op, allOrNone && !options.GeneratedContactRelation, saved, results, value, pass.rowOffset, thrown)
				for i := range failures {
					failures[i].RefusedByParent = true
				}
				return failures, err
			}
			return results, err
		}
		refusals.sources = sources
		refused := vm.refuseChildren(&engine, op, refusals, records, before, engineResults)
		pass.failures = append(pass.failures, refusals.failures...)
		if hasDMLFailures(beforeFailures) {
			refused = mergeDMLResults(beforeFailures, refused)
		}
		if !allOrNone {
			// The rows that run again get their Ids then.
			return vm.retryPartialTriggerDML(op, triggerInput, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, refused, rollback, pass)
		}
		if err := restoreRollback(); err != nil {
			return nil, err
		}
		return refused, nil
	}
	afterRecords := afterInputRecords
	// NATIVE flow_fault_side_effects/org.tsv selfmanybad. A partial save
	// with refused rows completes the surviving interviews before its
	// failed pass is rolled back.
	partialFlowTurn := func() bool {
		return !allOrNone && triggerRowFailure && (op == "insert" || op == "update" || op == "upsert") &&
			slices.ContainsFunc(afterRecords, func(r storage.Record) bool {
				return dml.HasRecordFlow(vm.Org.Objects[r.Object].Definition, op)
			})
	}
	if vm.installContextDepth == 0 {
		var err error
		afterRecords, err = vm.afterRecords(op, afterInputRecords, afterInputResults)
		if err != nil {
			if allOrNone {
				ensureRollback(false)
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
			}
			return nil, err
		}
		if op == "undelete" && hasAfterTrigger {
			for i := range afterRecords {
				engine.ShowRestoredMaster(&afterRecords[i])
			}
		}
		// A nested save can change a total on a row in this trigger view.
		// Let it reach the next parent when this group's triggers finish.
		var refused *summaryRefusals
		var landErr error
		runAfter := func(rows, old []storage.Record) ([]dml.Result, error) {
			var busy *dml.SummaryLanding
			if op == "update" && hasAfterTrigger {
				busy = engine.BusySummaryRows(rows[0].Object, rows)
				if busy != nil {
					defer busy.Remove()
				}
			}
			failures, err := vm.runListTriggers(triggerTimingAfter, op, rows, old, pass.apexListType, result)
			if busy != nil && err == nil {
				if extra := busy.Finish(); len(extra) > 0 {
					var group *summaryRefusals
					group, landErr = vm.landSummaryUpdates(&engine, busy, extra, allOrNone, rollback, result)
					if group != nil {
						if refused == nil {
							refused = group
						} else {
							for _, object := range group.objects {
								refused.add(object, group.byID[object])
							}
						}
					}
					return failures, landErr
				}
			}
			return failures, err
		}
		afterFailures, _, err := vm.runTriggerGroups(triggerTimingAfter, op, afterRecords, afterInputBefore, triggerGroupLimit, byID, runAfter)
		afterSources.survivors(afterFailures, "after trigger", &pass.failures)
		if landErr != nil {
			return refuse(nil, landErr)
		}
		// NATIVE refused_scalar_and_mixed/org.tsv:162-177. Finish the
		// other groups and retain their errors before selecting survivors.
		if refused != nil && err == nil {
			if hasDMLFailures(afterFailures) {
				engineResults = mergeAfterTriggerDMLResults(engineResults, afterFailures)
			}
			return refuse(refused, nil)
		}
		triggerRowFailure = triggerRowFailure || hasDMLFailures(afterFailures)
		if err != nil {
			ensureRollback(false)
			// An after undelete exception still lets the restored rows
			// reach their parents. The child exception ends the statement.
			// NATIVE nested_rollup/org.tsv guardLessUndelete.
			var parentErr error
			if op == "undelete" {
				engine.ReleaseSummaryHold()
				_, parentErr = vm.runSummaryUpdateTriggers(&engine, op, afterRecords, allOrNone, rollback, result)
			}
			if parentErr == nil {
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
			}
			return vm.triggerDMLFailure(op, allOrNone && !options.GeneratedContactRelation, afterInputRecords, results, value, pass.rowOffset, err)
		}
		if hasDMLFailures(afterFailures) {
			if op == "undelete" {
				for i := range afterFailures {
					if afterFailures[i].TriggerAddError {
						afterFailures[i].ID = afterRecords[i].ID
					}
				}
			}
			engineResults = mergeAfterTriggerDMLResults(engineResults, afterFailures)
			results = mergeAfterTriggerDMLResults(results, afterFailures)
			if !hasDMLSuccess(results) || !assignsBeforeRetry(op, allOrNone) && !vm.parentTurnBeforeRetry(&engine, op, flowsFirst, beforeTriggerRecords, results) && !vm.flowTurnBeforeRetry(op, afterRecords) && !partialFlowTurn() {
				return discard()
			}
			vm.takeRowsBack(&engine, op, afterRecords, afterFailures, recordsBeforeSave(afterInputBefore))
			afterRecords, afterInputBefore, _ = filterDMLInputs(afterRecords, afterInputBefore, nil, afterFailures)
		}
	}
	failedAttempt := (allOrNone || pass.processUpdate) && hasDMLFailures(results) || !allOrNone && (triggerRowFailure || retryEngineFailures || flowRefused && partialTriggers)
	flowTurn := failedAttempt && (vm.flowTurnBeforeRetry(op, afterRecords) || partialFlowTurn())
	lastPass := failedAttempt && !flowTurn && !vm.parentTurnBeforeRetry(&engine, op, flowsFirst, beforeTriggerRecords, results)
	if lastPass && !assignsBeforeRetry(op, allOrNone) {
		return discard()
	}
	engine.ReleaseSummaryHold()
	if op == "insert" || op == "update" {
		assignmentFailures, err := vm.applyAssignmentRuleUpdates(&engine, records, engineResults, result)
		if err != nil {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			return nil, err
		}
		if hasDMLFailures(assignmentFailures) {
			mergeDMLFailuresInPlace(engineResults, assignmentFailures)
			results = engineResults
			if hasDMLFailures(beforeFailures) {
				results = mergeDMLResults(beforeFailures, results)
			}
			return discard()
		}
	}
	if lastPass {
		return discard()
	}
	insertSize := 0
	if op == "insert" {
		insertSize = pass.operationSize
	}
	var automationErr error
	// A failed pass gets here for the turn of its flows or of its parents. These
	// judge the same total as in a pass that is kept.
	automated := (op == "insert" || op == "update") && vm.automationBeforeParents(&engine, afterRecords)
	if automated {
		automationErr = vm.automateSources(op, insertSize, &engine, afterRecords, afterInputBefore, allOrNone, rollback, result)
	}
	if automationErr == nil {
		// NATIVE parent_refusal sumBad, nested_rollup partial, upsert_order oneKindSave.
		// Both the surviving children and their parents finish their first turn.
		if pass.partOf != nil && len(afterRecords) > 0 {
			engine.HandTotalsOver(afterRecords[0].Object)
		}
		refusals, err := vm.runSummaryUpdateTriggers(&engine, op, afterRecords, allOrNone, rollback, result)
		if refusals != nil || err != nil {
			return refuse(refusals, err)
		}
		if failedAttempt && !flowTurn {
			return discard()
		}
	}
	if op == "insert" || op == "update" || op == "upsert" {
		if automationErr == nil && !automated {
			automationErr = vm.applyDeferredAutomation(insertSize, &engine, afterRecords, afterInputBefore, allOrNone, rollback, result)
		}
		if err := automationErr; err != nil {
			if failures, ok := flowActionInputDMLResults(op, results, err); ok || singleFlowRecordFailureResults(op, results, err) != nil {
				if !ok {
					failures = singleFlowRecordFailureResults(op, results, err)
				}
				if !allOrNone {
					if rollbackErr := restoreRollback(); rollbackErr != nil {
						return nil, rollbackErr
					}
				}
				return failures, nil
			}
			if failures, ok := processFailureDMLResults(op, results, afterRecords, err); ok {
				if allOrNone {
					// NATIVE flow_fault_chunks/org.tsv:290-305. A rejected
					// marker rolls this chunk back before the next one runs.
					var process *dml.ProcessFailure
					if op == "update" && pass.refusedBefore != nil && !errors.As(err, &process) {
						*pass.refusedBefore = true
					}
					return failures, nil
				}
				// NATIVE save_ends_texts/org.tsv:6-9,14-17 istest 62.0. The
				// next insert gets a different ID from the one in the error.
				// Keep only the source counter across the partial rollback.
				if op == "insert" && len(results) == 1 && len(afterRecords) == 1 && vm.testExecutionEntry != nil &&
					vm.savedFieldOrderContext() && !vm.testContext.SeeAllData && vm.currentSourceAPIVersion() == "62.0" && vm.userRunAsDepth() == 0 {
					row := afterRecords[0]
					if failure, ok := dml.FlowRowFailure(err); ok && failure.ReportsLongTextID(row.ID, vm.Org.Objects[row.Object].Definition) {
						defer vm.applyMaxIDSequencesForJournalRollback(map[string]uint64{row.Object: engine.IDs.Sequences[row.Object]})
					}
				}
				return vm.retryPartialTriggerDML(op, triggerInput, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, failures, rollback, pass)
			}
			if failures, ok := nestedTriggerSaveFailureResults(op, results, err); ok && !allOrNone {
				// NATIVE all rows fail, nothing commits
				// internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:18-21
				// anonymous 50.0 62.0 67.0 68.0: no retry of the other rows.
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
				return failures, nil
			}
			return nil, vm.failPartialAutomation(allOrNone, rollback, err)
		}
	}
	if failedAttempt {
		// NATIVE flow_source_limits/org.tsv retry. Trigger statics retain
		// the first pass, but its rolled-back writes are not charged.
		return discard()
	}
	engine.SettleAutomationTotals()
	pass.deletes.finish(true)
	if hasDMLSuccess(results) {
		if op == "insert" && (options.CaptureAutoResponseEmail || attachedEmailHeader) {
			if err := vm.applyAutoResponseActivities(&engine, records, targets, engineResults, options.CaptureAutoResponseEmail, result); err != nil {
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
				return nil, err
			}
		}
		vm.queueDuplicateReports(engine.TakeDuplicateReports())
		vm.rebuildDMLObjectIndexes(records, engineResults)
		vm.clearCustomDataCache()
		if options.CaptureTaskAssignmentEmail {
			vm.captureTaskAssignmentNotificationRequests(results, result)
		}
	}
	return results, nil
}

func (vm *VM) rebuildDMLObjectIndexes(records []storage.Record, results []dml.Result) {
	if vm == nil || vm.Org == nil {
		return
	}
	seen := make(map[string]bool)
	for i, record := range records {
		if i < len(results) && !results[i].Success {
			continue
		}
		objectName := strings.TrimSpace(record.Object)
		if objectName == "" {
			continue
		}
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			objectName = canonical
		}
		key := strings.ToLower(objectName)
		if seen[key] {
			continue
		}
		seen[key] = true
		storage.RebuildObjectIndexes(vm.Org, objectName)
	}
}

func hasDMLSuccess(results []dml.Result) bool {
	for _, result := range results {
		if result.Success {
			return true
		}
	}
	return false
}

func dmlTraceObjectNames(records []storage.Record) []string {
	if len(records) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	var objects []string
	for _, record := range records {
		objectName := strings.TrimSpace(record.Object)
		if objectName == "" || seen[objectName] {
			continue
		}
		seen[objectName] = true
		objects = append(objects, objectName)
	}
	return objects
}

func dmlPriorRecordsByID(records []storage.Record) map[storage.ID]storage.Record {
	var out map[storage.ID]storage.Record
	for _, record := range records {
		if record.ID == "" {
			continue
		}
		if out == nil {
			out = make(map[storage.ID]storage.Record)
		}
		out[record.ID] = record.Clone()
	}
	return out
}

func appendDMLResultTrace(result *Result, op string, records []storage.Record, results []dml.Result) {
	if result == nil || len(results) == 0 {
		return
	}
	successes := 0
	failures := 0
	var errors []string
	for _, dmlResult := range results {
		if dmlResult.Success {
			successes++
			continue
		}
		failures++
		if dmlResult.Error != "" && len(errors) < 5 {
			errors = append(errors, dmlResult.Error)
		}
	}
	appendTraceLazy(result, "apex.dml."+op+".result", "apex.dml", func() map[string]any {
		return map[string]any{
			"operation": op,
			"objects":   dmlTraceObjectNames(records),
			"successes": successes,
			"failures":  failures,
			"errors":    errors,
		}
	})
}

func (vm *VM) apexRecordTypeInsertProfile(mode string) string {
	if mode == "" || len(vm.Org.Metadata.RecordTypeDescribeProfiles) == 0 {
		return ""
	}
	return strings.ToLower(vm.currentUserProfileName(vm.fieldPermissionPrincipal()))
}

func (vm *VM) applySObjectFieldDefaults(records []storage.Record, apexInsertMode string) {
	if vm.Org == nil {
		return
	}
	profile := vm.apexRecordTypeInsertProfile(apexInsertMode)
	for i := range records {
		objectName, ok := vm.resolveObjectName(records[i].Object)
		if !ok {
			continue
		}
		definition := vm.Org.Objects[objectName].Definition
		if !vm.scratchUngrantedRecordTypesApply() {
			definition = dml.WithoutScratchUngrantedRecordTypes(definition)
		}
		if records[i].Fields == nil {
			records[i].Fields = make(map[string]storage.Value)
		}
		retainDefaults := objectName == "Lead" || objectName == "Task"
		if _, ok := records[i].GetField("RecordTypeId"); !ok && !records[i].HasExplicitNull("RecordTypeId") {
			recordTypeID := dml.ApexProfileRecordTypeDefault(vm.Org, definition, profile)
			if recordTypeID == "" && apexInsertMode != "" {
				recordTypeID = vm.installedPermissionSetRecordTypeDefault(definition)
			}
			if recordTypeID == "" && (apexInsertMode == "" || !dml.UsesImplicitMasterRecordType(definition)) {
				recordTypeID = vm.defaultRecordTypeIDForRecord(objectName, definition, records[i])
			}
			if recordTypeID != "" {
				records[i].Fields["RecordTypeId"] = storage.IDValue(recordTypeID)
				if strings.EqualFold(objectName, "Account") && records[i].HasExplicitNull("LastName") {
					records[i].MarkDMLRecordTypeDefaulted()
				}
			}
		}
		held := storage.NewFieldFilter(records[i])
		for name, field := range definition.Fields {
			// Assignment state is derived by DML after validating caller inputs.
			if objectName == "PermissionSetAssignment" && name == "IsActive" {
				continue
			}
			// Read-only currency is supplied by the storage insert boundary,
			// after validation of the caller's writable fields.
			if strings.EqualFold(name, "CurrencyIsoCode") && !storage.FieldFlagValue(field.Createable, true) {
				continue
			}
			if held.MayHold(name) {
				if _, ok := records[i].GetField(name); ok {
					continue
				}
			}
			if records[i].HasExplicitNull(name) {
				continue
			}
			// Storage applies the unread default at save. Before-insert triggers
			// see the standard checkbox value until then.
			if objectName == "Lead" && name == "IsUnreadByOwner" && !field.DefaultValueFromMetadata {
				continue
			}
			field = storage.FieldWithInsertDefault(vm.Org, objectName, field)
			if value, ok := vm.defaultValueForRecordField(definition, records[i], field, true); ok {
				if objectName == "Lead" {
					value = dml.LeadInsertFieldDefault(vm.Org, definition, records[i], field, value)
				}
				records[i].Fields[name] = value
				held.Add(name)
				if retainDefaults {
					records[i].MarkInsertDefault(name, value)
				}
				if value.Kind == storage.ValueString && strings.ContainsAny(value.String, "\r\n") {
					records[i].MarkDefaultedLineBreak(name)
				}
			}
		}
	}
}

// A sole installed permission-set grant supplies the omitted insert ID while
// describe retains the profile's Master mapping (managed_installed_rt_contact).
func (vm *VM) installedPermissionSetRecordTypeDefault(definition storage.ObjectDefinition) storage.ID {
	if len(definition.RecordTypes) == 0 || hasNonMasterDefaultRecordType(definition.RecordTypes) {
		return ""
	}
	sets := vm.Org.Objects["PermissionSet"]
	if len(sets.Definition.Metadata) == 0 {
		return ""
	}
	var candidate storage.ID
	for _, id := range vm.CurrentUserPermissionSetIDs() {
		grants := sets.Definition.Metadata[storage.PermissionSetRecordTypeGrantKey(storage.ID(id))]
		if grants == "" {
			continue
		}
		_, set, ok := storage.LookupRecordByID(sets.Records, storage.ID(id))
		if !ok || set.Fields["NamespacePrefix"].String == "" {
			continue
		}
		grantedIDs := strings.Fields(grants)
		for _, rt := range definition.RecordTypes {
			if !rt.Active || rt.ID == "" || isDescribeOnlyMasterRecordTypeID(rt.ID) ||
				!slices.Contains(grantedIDs, string(storage.IDIdentityKey(rt.ID))) {
				continue
			}
			if candidate != "" && !storage.IDsEqual(candidate, rt.ID) {
				return ""
			}
			candidate = rt.ID
		}
	}
	return candidate
}

func (vm *VM) defaultRecordTypeIDForRecord(objectName string, definition storage.ObjectDefinition, record storage.Record) storage.ID {
	if policy := dmlPolicyForObject(objectName); policy != nil && policy.defaultRecordTypeID != nil {
		if id := policy.defaultRecordTypeID(vm, definition, record); id != "" {
			if isDescribeOnlyMasterRecordTypeID(id) {
				return ""
			}
			return id
		}
	}
	id := defaultRecordTypeID(definition)
	if isDescribeOnlyMasterRecordTypeID(id) {
		return ""
	}
	return id
}

func isDescribeOnlyMasterRecordTypeID(id storage.ID) bool {
	return storage.IDsEqual(id, storage.ID("012000000000000AAA"))
}

func (vm *VM) applyBeforeDMLDerivedFields(records []storage.Record) {
	if vm.Org == nil {
		return
	}
	for i := range records {
		objectName, ok := vm.resolveObjectName(records[i].Object)
		if !ok {
			continue
		}
		if strings.EqualFold(objectName, "UserRole") {
			vm.ensureUserRoleGroup(records[i])
		}
		policy := dmlPolicyForObject(objectName)
		if policy == nil || policy.beforeDMLDerivedFields == nil {
			continue
		}
		policy.beforeDMLDerivedFields(vm, &records[i])
	}
}

func (vm *VM) stripTransientDMLDerivedFields(records []storage.Record) {
	if vm == nil || vm.Org == nil {
		return
	}
	for i := range records {
		objectName, ok := vm.resolveObjectName(records[i].Object)
		if !ok {
			continue
		}
		policy := dmlPolicyForObject(objectName)
		if policy == nil {
			continue
		}
		for _, field := range policy.transientDMLDerivedFields {
			delete(records[i].Fields, field)
			delete(records[i].ExplicitNulls, field)
		}
	}
}

func (vm *VM) applyStoredDMLDerivedFields(op string, records []storage.Record, results []dml.Result) error {
	if vm == nil || vm.Org == nil {
		return nil
	}
	for i, result := range results {
		if !result.Success || i >= len(records) {
			continue
		}
		objectName, ok := vm.resolveObjectName(records[i].Object)
		if !ok {
			continue
		}
		policy := dmlPolicyForObject(objectName)
		created := op == "insert" || (op == "upsert" && result.Created)
		insertDerived := created && policy != nil && policy.storedInsertDerivedFields != nil
		storedDerived := policy != nil && policy.storedDMLDerivedFields != nil
		testViewDates := op == "insert" && vm.testContext != nil && !vm.testContext.SeeAllData && vm.testContext.RunAsDepth == 0 && testSObjectHasViewDateDefaults(objectName)
		if !insertDerived && !storedDerived && !testViewDates {
			continue
		}
		id := result.ID
		if id == "" {
			id = records[i].ID
		}
		if id == "" {
			continue
		}
		object, ok := vm.Org.Objects[objectName]
		if !ok {
			continue
		}
		recordID, record, ok := storage.LookupRecordByID(object.Records, id)
		if !ok {
			continue
		}
		vm.recordIsolationJournalMutation(objectName, recordID, record, true)
		if insertDerived || testViewDates {
			record = cloneRuntimeSnapshotRecord(record)
		}
		if insertDerived {
			if err := policy.storedInsertDerivedFields(vm, &record); err != nil {
				return err
			}
		}
		if storedDerived {
			policy.storedDMLDerivedFields(vm, &record)
		}
		if testViewDates {
			applyTestSObjectViewDateDefaults(object.Definition, &record)
		}
		object.PutRecord(recordID, record)
		vm.Org.Objects[objectName] = object
		if insertDerived {
			storage.RebuildObjectIndexes(vm.Org, objectName)
		}
		vm.ensureUserRoleGroup(record)
	}
	return nil
}

func (vm *VM) applyTestSObjectNameDefaults(records []storage.Record, defaultMissing bool) {
	if vm.Org == nil {
		return
	}
	for i := range records {
		objectName, ok := vm.resolveObjectName(records[i].Object)
		if !ok {
			continue
		}
		vm.applyTestSObjectNameDefault(vm.Org.Objects[objectName].Definition, &records[i], defaultMissing)
	}
}

func (vm *VM) defaultValueForRecordField(definition storage.ObjectDefinition, record storage.Record, field storage.Field, inserting bool) (storage.Value, bool) {
	if definition.APIName == "ContentVersion" && field.APIName == "SharingPrivacy" {
		if value, ok := dml.ContentVersionPrivacyDefault(vm.Org, record); ok {
			return value, true
		}
	}
	if !dml.PersonAccountCustomFieldDefaultAllowed(vm.Org, definition, record, field) {
		return storage.Value{}, false
	}
	// Only the currency default reads the running user. Resolving the user id
	// walks the user object's fields, and this runs for every field of every
	// DML row without a value.
	if strings.EqualFold(field.APIName, "CurrencyIsoCode") {
		if value, ok := storage.CurrencyDefaultForField(vm.Org, storage.ID(vm.currentUserID()), field); ok {
			return value, true
		}
	}
	if inserting {
		if value, ok := dml.EvaluateFieldDefaultGlobal(vm.Org, field, vm.currentUserID); ok {
			return value, true
		}
	}
	rawDefault := strings.TrimSpace(field.DefaultValue)
	// This runs for every field of every DML row without a value. Resolve the
	// formula actor (user id and fixture permission fields) only when a
	// default formula is evaluated; most fields never reach that point.
	options := func() dml.FormulaEvaluationOptions {
		defaults := vm.formulaEvaluationOptions()
		defaults.LineFeedBR = true
		return defaults
	}
	if vm != nil && vm.Org != nil && (strings.Contains(rawDefault, "$RecordType") || vmFormulaDefaultShouldEvaluate(field, rawDefault) || dml.FormulaDefaultShouldEvaluate(field, rawDefault)) {
		if value, _, ok := dml.EvaluateRecordFormulaValueInOrgWithOptions(rawDefault, field, vm.Org, definition, record, options()); ok {
			return value, true
		}
	}
	if value, ok := storage.DefaultValueForRecordField(definition, record, field); ok {
		return value, true
	}
	if vm == nil || vm.Org == nil || rawDefault == "" {
		return storage.Value{}, false
	}
	value, _, ok := dml.EvaluateRecordFormulaValueInOrgWithOptions(rawDefault, field, vm.Org, definition, record, options())
	return value, ok
}

func (vm *VM) applyTestSObjectNameDefault(definition storage.ObjectDefinition, record *storage.Record, defaultMissing bool) {
	if vm.testContext == nil || record == nil || record.Fields == nil {
		return
	}
	if storage.IsCustomSettingDefinition(definition) && strings.EqualFold(definition.Metadata["customSettingsType"], "List") {
		return
	}
	if value, ok := record.GetField("Name"); ok {
		if value.Kind != storage.ValueNull && !record.HasExplicitNull("Name") {
			return
		}
	} else if !defaultMissing && !record.HasExplicitNull("Name") {
		return
	}
	field, ok := definition.Fields["Name"]
	if !ok || !field.Required || field.Type != storage.FieldString || field.AutoNumber || field.DefaultValue != "" {
		return
	}
	apiName := strings.ToLower(definition.APIName)
	if !strings.HasSuffix(apiName, "__c") && !strings.HasSuffix(apiName, "__e") {
		return
	}
	// Declared Text NameFields use the engine's insert default. A test label
	// must not replace the missing value before that default is applied.
	if strings.HasSuffix(apiName, "__c") && strings.EqualFold(definition.Metadata["nameFieldType"], "Text") && !storage.IsCustomSettingDefinition(definition) {
		return
	}
	if record.HasExplicitNull("Name") && strings.HasSuffix(apiName, "__c") && field.Type == storage.FieldString && !field.AutoNumber {
		return
	}
	name := strings.TrimSpace(definition.Label)
	if name == "" {
		name = strings.TrimSuffix(definition.APIName, "__c")
		name = strings.TrimSuffix(name, "__e")
	}
	if name == "" {
		name = "Test Record"
	}
	record.Fields["Name"] = storage.StringValue(name)
	delete(record.ExplicitNulls, "Name")
}

func successfulDMLInputs(records, before []storage.Record, results []dml.Result) ([]storage.Record, []storage.Record, []dml.Result) {
	filteredRecords := make([]storage.Record, 0, len(records))
	filteredBefore := make([]storage.Record, 0, len(before))
	filteredResults := make([]dml.Result, 0, len(results))
	for i, record := range records {
		if i >= len(results) || !results[i].Success {
			continue
		}
		filteredRecords = append(filteredRecords, record)
		if i < len(before) {
			filteredBefore = append(filteredBefore, before[i])
		}
		filteredResults = append(filteredResults, results[i])
	}
	return filteredRecords, filteredBefore, filteredResults
}

func (vm *VM) applyUpsertDML(parents *parentLookup, records []storage.Record, targets []*Value, parentFailures []dml.Result, allOrNone, mixedObjects bool, externalIDField, listType string, options dml.Options, result *Result) (out []dml.Result, outErr error) {
	var keyFailures []dml.Result
	if externalIDField != "" && options.UpsertRowsAreNew {
		keyFailures = parentFailures
	} else if externalIDField != "" {
		if err := vm.validateDatabaseUpsertExternalIDField(records, externalIDField); err != nil {
			return nil, err
		}
		vm.fieldKeyProjectAutoNumberUpsertKey(records, targets, externalIDField)
		// R071/R072/R074/R076/R077/R079: classify only unambiguous keys.
		// Assigning the first matching Id would bypass the engine's key error.
		failures := make([]dml.Result, len(records))
		for i, record := range records {
			failures[i] = dml.Result{Success: true}
			objectName := record.Object
			if canonical, ok := vm.resolveObjectName(objectName); ok {
				objectName = canonical
			}
			object := vm.Org.Objects[objectName]
			field, key, present := upsertMatchField(object.Definition, vm.Org.Namespace, record, externalIDField)
			metadata := object.Definition.Fields[field]
			if strings.EqualFold(field, "Id") || !(metadata.ExternalID || metadata.IDLookup) {
				continue
			}
			if failure, invalid := dml.UpsertTextExternalIDLengthFailure(objectName, field, metadata, key); invalid {
				failures[i] = failure
				continue
			}
			if record.ID != "" {
				// Preserve Id upserts with omitted selectors. An explicitly
				// cleared external selector retains the missing-key row error.
				if record.HasExplicitNull(field) {
					failures[i] = fieldKeyMissingUpsertArgument(field)
				}
				continue
			}
			upsertKey := dml.NewUpsertKey(field, metadata, key)
			// NATIVE upsert_key_more/org.tsv spaces_*
			if !present || key.Kind == storage.ValueString && key.String == "" || upsertKey.Blank() {
				failures[i] = fieldKeyMissingUpsertArgument(field)
				continue
			}
			if ids := upsertKey.Matches(object, 0); len(ids) > 1 {
				matches := make([]string, len(ids))
				for j, id := range ids {
					matches[j] = apexIDTo18(string(id))
				}
				failures[i] = storedUpsertDuplicateResult(objectName, field, metadata, key, matches, len(records) > 1 || !allOrNone)
			}
		}
		// NATIVE parent_key_access/org.tsv:18-25. A failed parent keeps its
		// row error. Only rows with resolved parents compete for a key.
		for i, failure := range parentFailures {
			if dmlRowFailed(parentFailures, i) {
				failures[i] = failure
			}
		}
		if len(records) > 1 && recordsShareSingleObject(records) {
			for start := 0; start < len(records); start += 200 {
				end := min(start+200, len(records))
				vm.refuseDuplicateUpsertKeys(records[start:end], externalIDField, failures[start:end])
			}
		}
		keyFailures = failures
	}
	if vm.upsertSavesInGroups(records, options, mixedObjects) {
		appendTraceLazy(result, "apex.dml.upsert", "apex.dml", func() map[string]any {
			return vm.traceDMLArgs("upsert", records, len(records))
		})
		return vm.applyMixedUpsertDML(parents, records, targets, keyFailures, allOrNone, externalIDField, listType, options, result)
	}
	if externalIDField != "" {
		failures := keyFailures
		if hasDMLFailures(failures) {
			if allOrNone {
				return failures, nil
			}
			records, _, targets = filterDMLInputs(records, nil, targets, failures)
			if len(records) == 0 {
				return failures, nil
			}
			defer func() {
				switch retry := outErr.(type) {
				case nil:
					out = mergeDMLResults(failures, out)
				case *processUpsertRetry:
					// The retry snapshot still includes the rows removed by preflight.
					retry.results = mergeDMLResults(failures, retry.results)
				}
			}()
		}
	}
	appendTraceLazy(result, "apex.dml.upsert", "apex.dml", func() map[string]any {
		return vm.traceDMLArgs("upsert", records, len(records))
	})
	// A before trigger can perform nested work even if it refuses every
	// input. No later stage can reconstruct that earlier boundary.
	// NATIVE refused_scalar_and_mixed/org.tsv:178-329,426-577.
	rollback := vm.beginDMLRollbackPoint(true, false)
	restoreRollback := rollback.DiscardSave
	defer func() {
		if !rollback.Open() {
			return
		}
		if outErr != nil || !hasDMLSuccess(out) || allOrNone && hasDMLFailures(out) {
			if err := restoreRollback(); err != nil {
				out, outErr = nil, err
			}
			return
		}
		rollback.Keep()
	}()
	var partialAfterTriggerBackup storage.OrgState
	partialAfterTriggerBackupReady := false
	ensurePartialAfterTriggerBackup := func() {
		if partialAfterTriggerBackupReady {
			return
		}
		partialAfterTriggerBackup = snapshotRuntimeOrgState(vm.Org)
		partialAfterTriggerBackupReady = true
	}
	contactRelations := vm.managesDirectContactRelations(records)
	kinds := make([]string, len(records))
	before := make([]storage.Record, len(records))
	for i, record := range records {
		kind, old, err := vm.classifyUpsert(record, externalIDField)
		if err != nil {
			return nil, err
		}
		kinds[i] = kind
		dml.ShowHeldSummaries(vm.Org, old.Object, &old)
		before[i] = old
		vm.setStoredKey(&records[i], old, externalIDField)
		if kind == "update" && records[i].ID == "" && old.ID != "" {
			records[i].ID = old.ID
		}
	}
	for i, kind := range kinds {
		if kind != "insert" {
			continue
		}
		insertRecord := []storage.Record{records[i]}
		vm.applySObjectFieldDefaults(insertRecord, "")
		vm.applyBeforeDMLDerivedFields(insertRecord)
		records[i] = insertRecord[0]
	}
	var omissions flowOmissions
	beforeFailures := make([]dml.Result, len(records))
	for _, kind := range []string{"insert", "update"} {
		groupRecords, groupBefore, indices := groupedDMLInputs(records, before, kinds, kind)
		triggerRecords := groupRecords
		if kind == "update" {
			triggerRecords = vm.hydrateUpdateTriggerRecords(groupRecords, groupBefore)
		}
		vm.applyBeforeDMLDerivedFields(triggerRecords)
		flowFailures, err := vm.beforeSaveFlowRefusals(triggerRecords, kind == "update" && (externalIDField == "" || !allOrNone), options.AllowFieldTruncation, result, func(i int, part string) { omissions.note(indices[i], part) })
		if err != nil {
			if allOrNone {
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
			}
			return nil, err
		}
		if hasDMLFailures(flowFailures) {
			var left []int
			for i, index := range indices {
				if flowFailures[i].Success {
					left = append(left, index)
				} else {
					beforeFailures[index] = flowFailures[i]
				}
			}
			indices = left
			groupRecords, _, _ = filterDMLInputs(groupRecords, nil, nil, flowFailures)
			triggerRecords, groupBefore, _ = filterDMLInputs(triggerRecords, groupBefore, nil, flowFailures)
		}
		vm.applyBeforeDMLDerivedFields(triggerRecords)
		if kind == "insert" && !allOrNone && options.PreserveCustomKeyUpsertList && externalIDField != "" {
			vm.normalizeBeforeInsertTriggerText(triggerRecords, externalIDField)
		}
		var observers []triggerWriteObserver
		if kind == "insert" && externalIDField != "" && !strings.EqualFold(externalIDField, "Id") {
			observers = append(observers, vm.observeUpsertTriggerKeyWrites(externalIDField, indices, beforeFailures))
		}
		failures, err := vm.runListTriggers(triggerTimingBefore, kind, triggerRecords, groupBefore, listType, result, observers...)
		if err != nil {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			return refusedUpsert(records, kinds, allOrNone, err)
		}
		for groupIndex, failure := range failures {
			if groupIndex < len(indices) && !failure.Success && failure.Error != "" {
				beforeFailures[indices[groupIndex]] = failure
			}
		}
		if kind == "update" {
			preserveUpdateExplicitNulls(triggerRecords, groupRecords)
			for i, index := range indices {
				vm.markInheritedUserLocale(&triggerRecords[i], groupRecords[i], groupBefore[i], targets[index])
			}
			removeUnchangedHydratedDMLFields(triggerRecords, groupRecords, groupBefore)
		}
		vm.applyBeforeDMLDerivedFields(triggerRecords)
		for groupIndex, index := range indices {
			if groupIndex < len(triggerRecords) {
				records[index] = triggerRecords[groupIndex]
			}
		}
	}
	for i, kind := range kinds {
		if kind != "insert" {
			continue
		}
		insertRecord := []storage.Record{records[i]}
		vm.applyTestSObjectNameDefaults(insertRecord, true)
		records[i] = insertRecord[0]
	}
	if hasDMLFailures(beforeFailures) {
		if allOrNone {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			return beforeFailures, nil
		}
		records, before, targets, kinds = filterUpsertInputs(records, before, targets, kinds, beforeFailures)
		if len(records) == 0 {
			return beforeFailures, nil
		}
		// Keep results aligned with the filtered inputs through after-trigger
		// processing, then restore the original row order for callers and retries.
		defer func() {
			if retry, ok := outErr.(*processUpsertRetry); ok {
				retry.results = mergeDMLResults(beforeFailures, retry.results)
			} else if out != nil {
				out = mergeDMLResults(beforeFailures, out)
			}
		}()
	}
	if err := parents.resolveSameBatchParentRelationships(records, targets); err != nil {
		if allOrNone {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
		}
		return nil, err
	}
	vm.stripTransientDMLDerivedFields(records)
	if err := vm.applyPerRecordDMLTargetOptions("upsert", records, targets); err != nil {
		return nil, err
	}
	engine := vm.newDeferredAutomationDMLEngine(result)
	if contactRelations {
		engine.PendingContactRelations = make(map[storage.ID]dml.ContactRelationChanges)
	}
	engine.Options = options
	engine.Options.AllowBatchUniqueValueSwap = allOrNone
	engine.Options.EnforceUpsertIDInsertDuplicateRules = true
	engine.Options.PartialSave = !allOrNone
	// Native scalar upsert rows apply duplicate rules to matched updates as
	// well as inserts. List routes retain their shipping behavior.
	if len(records) == 1 && !engine.Options.PreserveCustomKeyUpsertList {
		engine.Options.EnforceDuplicateRules = true
		engine.Options.UpsertChangedExactDuplicatesOnly = true
	}
	engine.PriorRecords = dmlPriorRecordsByID(before)
	hasAfterTrigger := vm.hasAfterTriggerForDML("upsert", records)
	if !allOrNone && hasAfterTrigger {
		ensurePartialAfterTriggerBackup()
	}
	if hasAfterTrigger && vm.installContextDepth == 0 {
		// The hold spans both groups: each group's triggers see the roll-up
		// with the earlier group landed.
		engine.BeginSummaryHold("upsert", records)
		engine.MarkSummaryHoldUpsert()
		defer engine.DropSummaryHold()
	}
	var results []dml.Result
	engine.Options.AllowApexIDLookupUpsert = true
	// The rows were matched before the triggers. Two new rows with the same number are
	// both saved. NATIVE upsert_key_more/org.tsv type_num
	engine.Options.UpsertRowsAreNew = true
	if externalIDField != "" {
		results = engine.UpsertWithExternalID(records, externalIDField)
	} else {
		results = engine.Upsert(records)
	}
	omissions.resume(&engine, results, saveRows{}.survivors(beforeFailures, "", nil))
	relationChanges := engine.PendingContactRelations
	if contactRelations {
		failed, err := vm.applyPendingContactRelations(&engine, "upsert", results, allOrNone, result)
		if err != nil || (failed && !allOrNone) {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			if err != nil {
				return nil, err
			}
			return nil, &processUpsertRetry{results: results}
		}
	}
	appendDMLResultTrace(result, "upsert", records, results)
	if allOrNone {
		for _, dmlResult := range results {
			if !dmlResult.Success {
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
				return results, nil
			}
		}
	}
	if err := vm.applyStoredDMLDerivedFields("upsert", records, results); err != nil {
		if rollbackErr := restoreRollback(); rollbackErr != nil {
			return nil, rollbackErr
		}
		return nil, err
	}
	for _, kind := range []string{"insert", "update"} {
		groupRecords, groupBefore, groupResults, indices := successfulGroupedDMLInputs(records, before, results, kinds, kind)
		afterRecords, err := vm.afterRecords(kind, groupRecords, groupResults)
		if err != nil {
			if allOrNone {
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
			}
			return results, err
		}
		afterFailures, err := vm.runListTriggers(triggerTimingAfter, kind, afterRecords, groupBefore, listType, result)
		if err != nil {
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			return refusedUpsert(records, kinds, allOrNone, err)
		}
		if hasDMLFailures(afterFailures) {
			rollbackRelations := false
			for groupIndex, failure := range afterFailures {
				if groupIndex < len(indices) && !failure.Success && failure.Error != "" {
					index := indices[groupIndex]
					_, changed := relationChanges[storage.IDIdentityKey(results[index].ID)]
					rollbackRelations = rollbackRelations || changed
					results[index] = failure
				}
			}
			if allOrNone {
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
				return results, nil
			}
			if rollbackRelations || contactRelations && kind == "insert" {
				if rollbackErr := restoreRollback(); rollbackErr != nil {
					return nil, rollbackErr
				}
				return nil, &processUpsertRetry{results: results}
			}
			ensurePartialAfterTriggerBackup()
			vm.takeRowsBack(&engine, kind, afterRecords, afterFailures, partialAfterTriggerBackup.Objects)
			afterRecords = filterAfterTriggerRecords(afterRecords, afterFailures)
		}
		if kind == "update" {
			// A parent that the insert group already fired for fires again
			// when this group's children belong to it and still change its
			// roll-up (review_round7 b_single: PA twice; b_same, b_two: once).
			engine.RequeueRenderedSummaryUpdates(afterRecords)
			engine.ReleaseSummaryHold()
		} else {
			// The insert group has landed when the update group's triggers run;
			// the update has not (sf4_mixed_upsert). Only the parents of the
			// inserted children fire now, reading the same landed values
			// (review_round6 m_none, review_round7 b_two).
			engine.LandSummaryHold(afterRecords)
			engine.SetSummaryTakeScope(afterRecords)
		}
		automated := vm.automationBeforeParents(&engine, afterRecords)
		var automationErr error
		if automated {
			automationErr = vm.automateSources(kind, 0, &engine, afterRecords, groupBefore, allOrNone, rollback, result)
		}
		var refusals *summaryRefusals
		var summaryErr error
		if automationErr == nil {
			refusals, summaryErr = vm.runSummaryUpdateTriggers(&engine, "upsert", nil, allOrNone, rollback, result)
		}
		engine.ClearSummaryTakeScope()
		if summaryErr != nil {
			if thrown := summaryTriggerException(summaryErr); thrown != nil {
				if refused, err := refuseUpsertGroup(records, thrown); err == nil {
					for i := range refused {
						refused[i].UpsertCreated = kinds[i] == "insert"
					}
					return refused, nil
				}
			}
			return results, summaryErr
		}
		if refusals != nil {
			results = vm.refuseChildren(&engine, "upsert", refusals, records, before, results)
			if rollbackErr := restoreRollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			if allOrNone {
				return results, nil
			}
			return nil, &processUpsertRetry{results: results}
		}
		if !automated {
			automationErr = vm.applyDeferredAutomation(0, &engine, afterRecords, groupBefore, allOrNone, rollback, result)
		}
		if err := automationErr; err != nil {
			if failures, ok := flowActionInputDMLResults("upsert", results, err); ok {
				if !allOrNone {
					if rollbackErr := restoreRollback(); rollbackErr != nil {
						return nil, rollbackErr
					}
				}
				return failures, nil
			}
			if failures, ok := processFailureDMLResults("upsert", results, afterRecords, err); ok {
				if !allOrNone {
					if rollbackErr := restoreRollback(); rollbackErr != nil {
						return nil, rollbackErr
					}
					return nil, &processUpsertRetry{results: failures}
				}
				return failures, nil
			}
			return results, vm.failPartialAutomation(allOrNone, rollback, err)
		}
	}
	engine.SettleAutomationTotals()
	if hasDMLSuccess(results) {
		if len(records) == 1 && !engine.Options.PreserveCustomKeyUpsertList && externalIDField != "" && !strings.EqualFold(externalIDField, "Id") {
			vm.queueDuplicateReports(engine.TakeDuplicateReports())
		}
		vm.rebuildDMLObjectIndexes(records, results)
		vm.clearCustomDataCache()
	}
	return results, nil
}

// Only a list with observable save phases needs grouped upsert.
func (vm *VM) upsertSavesInGroups(records []storage.Record, options dml.Options, mixedObjects bool) bool {
	if options.UpsertRowsAreNew {
		return true // Only this path takes the caller's matches.
	}
	if !options.PreserveCustomKeyUpsertList || vm.dmlDepth > 1 && vm.triggerDepth == 0 {
		return false
	}
	return vm.hasAutomationForDML(records) || vm.hasSummarySideEffectsForDML(records) ||
		vm.hasTriggersForDML("insert", records) || vm.hasTriggersForDML("update", records) ||
		vm.managesDirectContactRelations(records) || mixedObjects && dml.HasSeparatedKeys(vm.Org, records)
}

// dmlRowFailed reports whether row i of a statement already has an error.
func dmlRowFailed(results []dml.Result, i int) bool {
	return i < len(results) && !results[i].Success && results[i].Error != ""
}

// applyMixedUpsertDML saves an upsert of a list in groups: every
// 200 rows of one type, first the new rows and then the stored ones, each with
// its triggers and automation. A group is matched when its 200 rows begin, so a
// row that an earlier group's trigger inserted is a stored one. Rows in
// keyFailures and rows with the same key in one 200 are refused before the
// triggers (key rows, noKey).
//
// A refused row stops at its error, the other rows of its group go on to the
// end (failAll rows). Then the group is undone and the groups after it still
// run, so the statement reports the refused rows of every group in list order
// (failBoth rows). An exception or a failed assertion of a trigger refuses
// every row of its group (thrown and assert rows), and so does one of a parent's
// roll-up trigger; a refused parent refuses its children (parentThrown and
// parentRefused rows). An Apex exception of the automation that names no row
// counts with the first row of its group: it leaves the statement at the end,
// unless a lower row was refused. Any other error ends the statement at once.
//
// After a refusal an all-or-none statement undoes all groups and leaves every
// input as it was before. A partial one runs the other rows of the group again
// (failPart rows) and keeps them.
//
// NATIVE internal/apextest/testdata/conformance/upsert_order/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) applyMixedUpsertDML(parents *parentLookup, records []storage.Record, targets []*Value, keyFailures []dml.Result, allOrNone bool, externalIDField, listType string, options dml.Options, result *Result) (out []dml.Result, outErr error) {
	hadID := make([]bool, len(records))
	for i, record := range records {
		hadID[i] = record.ID != ""
	}
	// NATIVE mixed_save_runs mixed and relations. A change of type
	// closes this run even when the next row has the same save kind.
	ends := typeRunEnds(records)
	var runs *dml.SaveRuns
	if len(ends) > 1 {
		runs = dml.NewSaveRuns(vm.Org, "upsert", records)
	}
	limits := vm.limits
	rollback := vm.beginDMLRollbackPoint(true, false)
	defer vm.finishSaveRuns(rollback, runs, vm.eventBusReplaySequence)
	defer func() {
		if outErr == nil && (!allOrNone || !hasDMLFailures(out)) {
			return
		}
		if err := vm.restoreSaveAttempt(rollback); err != nil {
			out, outErr = nil, err
			return
		}
		vm.restoreDepthCounters(limits)
		for i := range hadID {
			if i < len(out) && !hadID[i] {
				// The exception names only an Id the input had (idsByKey rows).
				out[i].ID = ""
			}
		}
	}()
	out = make([]dml.Result, len(records))
	var thrown error
	thrownRow := 0
	for start, end := 0, 0; start < len(records); start = end {
		end = min(start+200, len(records))
		if len(ends) != 0 {
			end = min(end, ends[0])
			if end == ends[0] {
				ends = ends[1:]
			}
		}
		groups := map[string][]int{}
		for i := start; i < end; i++ {
			if dmlRowFailed(keyFailures, i) {
				out[i] = keyFailures[i]
			}
			if dmlRowFailed(out, i) {
				continue
			}
			matchField := externalIDField
			if options.UpsertRowsAreNew {
				matchField = ""
			}
			kind, old, err := vm.classifyUpsert(records[i], matchField)
			if err != nil {
				return nil, err
			}
			vm.setStoredKey(&records[i], old, matchField)
			if kind == "update" && records[i].ID == "" {
				records[i].ID = old.ID
			}
			groups[kind] = append(groups[kind], i)
		}
		// Triggers see the stored rows in the order of their Ids (storedOrder rows).
		sortRowsByID(records, groups["update"])
		for _, kind := range []string{"insert", "update"} {
			group := make([]int, 0, len(groups[kind]))
			refusedInput := false
			checkText := len(groups[kind]) != 0 && !options.AllowFieldTruncation && len(vm.Triggers) != 0 &&
				len(vm.triggersForOperation(records[start].Object, triggerTimingBefore, kind)) != 0
			for _, index := range groups[kind] {
				if kind == "update" && vm.upsertRowDeleted(records[index]) {
					out[index] = dmlFailure("", "entity is deleted", "ENTITY_IS_DELETED", nil)
					if allOrNone {
						out[index].ID = records[index].ID
					}
					refusedInput = true
					continue
				}
				// NATIVE upsert_order longName. An invalid value stays out of
				// both trigger lists and does not cause a retry.
				if checkText && vm.newRefusals() && index < len(targets) && targets[index] != nil {
					if _, attached := targets[index].Fields[sobjectDMLOptionsField]; !attached {
						if failure := dml.GivenValueFailure(vm.Org, records[index].Object, records[index], vm.shortNumberRefusal()); failure.Error != "" {
							// NATIVE dml_write_edges upsert_long_value: a
							// refused new row still reports isCreated.
							failure.UpsertCreated = kind == "insert"
							out[index] = failure
							refusedInput = true
							continue
						}
					}
				}
				group = append(group, index)
			}
			for attempt := 0; len(group) > 0; attempt++ {
				groupRecords := make([]storage.Record, len(group))
				groupTargets := make([]*Value, len(group))
				for i, index := range group {
					groupRecords[i], groupTargets[i] = records[index], targets[index]
					if !allOrNone {
						// The next run starts from the row as it was given.
						groupRecords[i] = records[index].Clone()
					}
				}
				groupLimits := vm.limits
				mark := vm.beginDMLRollbackPoint(true, false)
				saved, err := vm.saveUpsertRows(parents, groupRecords, groupTargets, kind, allOrNone, externalIDField, listType, options, runs, mark, result)
				if err != nil {
					var apex *apexThrowError
					if !allOrNone || !errors.As(err, &apex) {
						mark.Keep() // The statement owns the error path.
						return nil, err
					}
					if first := slices.Min(group); thrown == nil || first < thrownRow {
						thrown, thrownRow = err, first
					}
				}
				for i, index := range group {
					if i < len(saved) {
						out[index] = saved[i]
					}
				}
				if err == nil && !hasDMLFailures(saved) && (!allOrNone || !refusedInput) {
					mark.Keep()
					break
				}
				if err := vm.restoreSaveAttempt(mark); err != nil {
					return nil, err
				}
				vm.restoreDepthCounters(groupLimits)
				survivors := make([]int, 0, len(group))
				for i, index := range group {
					if i < len(saved) && saved[i].Success {
						survivors = append(survivors, index)
					}
				}
				if allOrNone {
					break
				}
				group = survivors
				if attempt == 2 {
					// latePart rows
					for _, index := range group {
						out[index] = dmlFailure(records[index].ID, tooManyPartialRetries, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
					}
					break
				}
			}
		}
	}
	if thrown != nil && !hasDMLFailures(out[:thrownRow]) {
		return nil, thrown
	}
	return out, nil
}

// shortNumberRefusal reports code whose refusal of a number says only the number.
func (vm *VM) shortNumberRefusal() bool {
	return !apexversion.AtLeast(vm.currentMethod.APIVersion, 65)
}

// refusedUpsert answers for a trigger that threw in the single pass of an upsert.
// A partial upsert returns failures for the affected group (upsert_order
// thrown rows). Lists with several observable groups use saveUpsertRows.
func refusedUpsert(records []storage.Record, kinds []string, allOrNone bool, err error) ([]dml.Result, error) {
	if !allOrNone && recordsShareSingleObject(records) && !slices.ContainsFunc(kinds, func(kind string) bool { return kind != kinds[0] }) {
		rows := slices.Clone(records)
		if kinds[0] == "insert" {
			for i := range rows {
				rows[i].ID = ""
			}
		}
		if refused, other := refuseUpsertGroup(rows, err); other == nil {
			return refused, nil
		}
	}
	return nil, dmlExceptionFromTriggerError("upsert", err)
}

// upsertRowDeleted reports whether a trigger deleted a matched row since its
// chunk began. Such a row fires no triggers (nestedKey "delete 1" rows).
func (vm *VM) upsertRowDeleted(record storage.Record) bool {
	objectName := record.Object
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	_, stored, ok := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, record.ID)
	return ok && stored.System.IsDeleted
}

// refuseUpsertGroup gives every row of a group the exception of its trigger as
// its error (refusedNewThrownStored to thrownNewRefusedStored rows). A failed
// assertion counts like an exception (assertBefore and assertAfter rows).
func refuseUpsertGroup(records []storage.Record, err error) ([]dml.Result, error) {
	message, refused := triggerErrorRefusal(err)
	var execution *triggerExecutionError
	if errors.As(err, &execution) && !strings.Contains(execution.detail, ": maximum trigger depth exceeded\n") {
		// The row error names the trigger, its event and the Apex stack.
		message, refused = execution.detail, true
	}
	if !refused {
		return nil, err
	}
	results := make([]dml.Result, len(records))
	for i, record := range records {
		results[i] = dmlFailure(record.ID, message, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
	}
	return results, nil
}

// saveUpsertRows saves the new or the stored rows of one chunk of an upsert once,
// with their triggers and automation. A row that is refused goes no further, the
// others do. applyMixedUpsertDML then goes back to rollback, the group's own mark.
func (vm *VM) saveUpsertRows(parents *parentLookup, records []storage.Record, targets []*Value, kind string, allOrNone bool, externalIDField, listType string, options dml.Options, runs *dml.SaveRuns, rollback *dml.SaveAttempt, result *Result) ([]dml.Result, error) {
	before := make([]storage.Record, len(records))
	for i, record := range records {
		before[i] = storage.Record{Object: record.Object}
		if kind == "update" {
			// The row was matched when its chunk began, so it has its Id.
			_, old, err := vm.classifyUpsert(record, "")
			if err != nil {
				return nil, err
			}
			dml.ShowHeldSummaries(vm.Org, old.Object, &old)
			before[i] = old
			continue
		}
		insertRecord := []storage.Record{record}
		vm.applySObjectFieldDefaults(insertRecord, "")
		vm.applyBeforeDMLDerivedFields(insertRecord)
		records[i] = insertRecord[0]
	}
	triggerRecords := slices.Clone(records)
	if kind == "update" {
		triggerRecords = vm.hydrateUpdateTriggerRecords(records, before)
	}
	vm.applyBeforeDMLDerivedFields(triggerRecords)
	var omissions flowOmissions
	flowFailures, err := vm.beforeSaveFlowRefusals(triggerRecords, kind == "update" && (externalIDField == "" || !allOrNone), options.AllowFieldTruncation, result, omissions.note)
	if err != nil {
		return nil, err
	}
	if !hasDMLFailures(flowFailures) {
		return vm.saveUpsertAfterFlows(omissions, parents, records, triggerRecords, before, targets, kind, allOrNone, externalIDField, listType, options, runs, rollback, result)
	}
	given, _, _ := filterDMLInputs(records, nil, nil, flowFailures)
	left, leftBefore, leftTargets := filterDMLInputs(triggerRecords, before, targets, flowFailures)
	if len(left) == 0 {
		return flowFailures, nil
	}
	var kept flowOmissions
	if len(omissions) > 0 {
		active := saveRows{}.survivors(flowFailures, "", nil)
		for i := range left {
			kept.note(i, omissions[active.slot(i)])
		}
	}
	saved, err := vm.saveUpsertAfterFlows(kept, parents, given, left, leftBefore, leftTargets, kind, allOrNone, externalIDField, listType, options, runs, rollback, result)
	if len(saved) == 0 {
		return nil, err
	}
	for i, k := 0, 0; i < len(records); i++ {
		if flowFailures[i].Success {
			records[i] = given[k]
			k++
		}
	}
	return mergeDMLResults(flowFailures, saved), err
}

// saveUpsertAfterFlows goes on with the rows that no flow before the save refused.
func (vm *VM) saveUpsertAfterFlows(omissions flowOmissions, parents *parentLookup, records, triggerRecords, before []storage.Record, targets []*Value, kind string, allOrNone bool, externalIDField, listType string, options dml.Options, runs *dml.SaveRuns, rollback *dml.SaveAttempt, result *Result) ([]dml.Result, error) {
	contactRelations := vm.managesDirectContactRelations(records)
	results := make([]dml.Result, len(records))
	// rows holds the position in results of each record that is still being saved.
	rows := make([]int, len(records))
	for i := range rows {
		rows[i] = i
	}
	vm.applyBeforeDMLDerivedFields(triggerRecords)
	if kind == "insert" && !allOrNone && options.PreserveCustomKeyUpsertList && externalIDField != "" {
		vm.normalizeBeforeInsertTriggerText(triggerRecords, externalIDField)
	}
	beforeFailures := make([]dml.Result, len(records))
	var observers []triggerWriteObserver
	if kind == "insert" && externalIDField != "" && !strings.EqualFold(externalIDField, "Id") {
		observers = append(observers, vm.observeUpsertTriggerKeyWrites(externalIDField, rows, beforeFailures))
	}
	failures, err := vm.runListTriggers(triggerTimingBefore, kind, triggerRecords, before, listType, result, observers...)
	if err != nil {
		return refuseUpsertGroup(records, err)
	}
	for i, failure := range failures {
		if !failure.Success && failure.Error != "" {
			beforeFailures[i] = failure
		}
	}
	if kind == "update" {
		preserveUpdateExplicitNulls(triggerRecords, records)
		for i := range triggerRecords {
			vm.markInheritedUserLocale(&triggerRecords[i], records[i], before[i], targets[i])
		}
		removeUnchangedHydratedDMLFields(triggerRecords, records, before)
	}
	vm.applyBeforeDMLDerivedFields(triggerRecords)
	copy(records, triggerRecords)
	if kind == "insert" {
		for i := range records {
			insertRecord := []storage.Record{records[i]}
			vm.applyTestSObjectNameDefaults(insertRecord, true)
			records[i] = insertRecord[0]
		}
	}
	all, allBefore := records, before
	if hasDMLFailures(beforeFailures) {
		rows = rows[:0]
		for i, failure := range beforeFailures {
			if !failure.Success && failure.Error != "" {
				results[i] = failure
			} else {
				rows = append(rows, i)
			}
		}
		records, before, targets = filterDMLInputs(records, before, targets, beforeFailures)
		if len(records) == 0 {
			return results, nil
		}
	}
	if err := parents.resolveSameBatchParentRelationships(records, targets); err != nil {
		return nil, err
	}
	vm.stripTransientDMLDerivedFields(records)
	if err := vm.applyPerRecordDMLTargetOptions("upsert", records, targets); err != nil {
		return nil, err
	}
	engine := vm.newDeferredAutomationDMLEngine(result)
	if contactRelations {
		engine.PendingContactRelations = make(map[storage.ID]dml.ContactRelationChanges)
	}
	engine.Options = options
	// Requests already matched by NextUpserts keep the engine's row-by-row
	// uniqueness check. Only an Apex group can exchange keys in one save.
	if !options.UpsertRowsAreNew {
		engine.Options.AllowBatchUniqueValueSwap = true
	}
	engine.Options.UpsertRowsAreNew = kind == "insert"
	engine.Options.EnforceUpsertIDInsertDuplicateRules = true
	engine.Options.PartialSave = !allOrNone
	engine.PriorRecords = dmlPriorRecordsByID(before)
	hasAfterTrigger := vm.hasAfterTriggerForDML(kind, records)
	if (hasAfterTrigger || len(vm.Org.SummaryHolds) > 0) && vm.installContextDepth == 0 {
		engine.BeginSummaryHold(kind, records)
		defer engine.DropSummaryHold()
	}
	engine.Options.AllowApexIDLookupUpsert = true
	saved := engine.UpsertRun(records, externalIDField, runs)
	omissions.resume(&engine, saved, saveRows{slots: rows})
	if contactRelations {
		if _, err := vm.applyPendingContactRelations(&engine, "upsert", saved, allOrNone, result); err != nil {
			return nil, err
		}
	}
	appendDMLResultTrace(result, "upsert", records, saved)
	if err := vm.applyStoredDMLDerivedFields("upsert", records, saved); err != nil {
		return nil, err
	}
	for i, dmlResult := range saved {
		results[rows[i]] = dmlResult
	}
	kinds := slices.Repeat([]string{kind}, len(records))
	groupRecords, groupBefore, groupResults, indices := successfulGroupedDMLInputs(records, before, saved, kinds, kind)
	if len(groupRecords) == 0 {
		return results, nil
	}
	afterRecords, err := vm.afterRecords(kind, groupRecords, groupResults)
	if err != nil {
		return results, err
	}
	afterFailures, err := vm.runListTriggers(triggerTimingAfter, kind, afterRecords, groupBefore, listType, result)
	if err != nil {
		return refuseUpsertGroup(all, err)
	}
	if hasDMLFailures(afterFailures) {
		for i, failure := range afterFailures {
			if !failure.Success && failure.Error != "" {
				results[rows[indices[i]]] = failure
			}
		}
		vm.takeRowsBack(&engine, kind, afterRecords, afterFailures, recordsBeforeSave(groupBefore))
		afterRecords, groupBefore, _ = filterDMLInputs(afterRecords, groupBefore, nil, afterFailures)
		if len(afterRecords) == 0 {
			return results, nil
		}
	}
	engine.ReleaseSummaryHold()
	automationBefore := groupBefore
	if kind == "insert" {
		// The triggers of a workflow update read the inserted row as Trigger.old
		// (workflowOld rows).
		automationBefore = nil
	}
	// The parents' roll-ups follow the automation of their children.
	if err := vm.automateSources(kind, 0, &engine, afterRecords, automationBefore, true, rollback, result); err != nil {
		if failures, ok := flowActionInputDMLResults("upsert", results, err); ok {
			return failures, nil
		}
		if failures, ok := processFailureDMLResults("upsert", results, afterRecords, err); ok {
			return failures, nil
		}
		return results, vm.failPartialAutomation(true, rollback, err)
	}
	refusals, err := vm.runSummaryUpdateTriggers(&engine, "upsert", nil, true, rollback, result)
	if thrown := summaryTriggerException(err); thrown != nil {
		refused, err := refuseUpsertGroup(all, thrown)
		for i := range refused {
			refused[i].UpsertCreated = kind == "insert"
		}
		return refused, err
	} else if err != nil {
		return results, err
	}
	if refusals != nil {
		return vm.refuseChildren(&engine, "upsert", refusals, all, allBefore, results), nil
	}
	engine.SettleAutomationTotals()
	vm.rebuildDMLObjectIndexes(all, results)
	vm.clearCustomDataCache()
	return results, nil
}

// recordsBeforeSave supplies prior rows for undo within a batch.
func recordsBeforeSave(before []storage.Record) map[string]storage.ObjectState {
	out := map[string]storage.ObjectState{}
	for _, row := range before {
		object, known := out[row.Object]
		if !known {
			object = storage.NewObjectState(storage.ObjectDefinition{})
			out[row.Object] = object
		}
		object.PutRecord(row.ID, row)
	}
	return out
}

// takeRowsBack takes the rows that an after trigger refused out of the store again,
// or puts back what before holds of them, and with them what they gave to the
// roll-ups of their parents. Every save of single rows undoes them here.
func (vm *VM) takeRowsBack(engine *dml.Engine, kind string, records []storage.Record, failures []dml.Result, before map[string]storage.ObjectState) {
	taken := map[string][]storage.Record{}
	for i, failure := range failures {
		if failure.Success || failure.Error == "" || i >= len(records) || records[i].ID == "" {
			continue
		}
		objectName := records[i].Object
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			objectName = canonical
		}
		storage.EnsureMutableObjectRecords(vm.Org, objectName)
		object, ok := vm.Org.Objects[objectName]
		if !ok {
			continue
		}
		id, stored, saved := storage.LookupRecordByID(object.Records, records[i].ID)
		if saved {
			taken[objectName] = append(taken[objectName], stored)
		}
		if previousID, previous, had := storage.LookupRecordByID(before[objectName].Records, records[i].ID); had {
			row := previous.Clone()
			if saved {
				preserveReadOnlyCalculatedFields(object.Definition, &row, stored)
			}
			object.PutRecord(previousID, row)
			taken[objectName] = append(taken[objectName], previous)
		} else if saved && kind == "insert" {
			vm.recordCreations.Forget(id)
			object.DeleteRecord(id)
		}
		vm.Org.Objects[objectName] = object
	}
	for _, objectName := range slices.Sorted(maps.Keys(taken)) {
		storage.RebuildObjectIndexes(vm.Org, objectName)
		engine.RowsTakenBack(objectName, taken[objectName])
	}
}

// An explicit text key can pass upsert matching and then overflow when an
// insert trigger changes it. Keep the last trigger's error only while the
// selector remains oversized, and retain the row's insert classification.
func (vm *VM) observeUpsertTriggerKeyWrites(externalIDField string, indices []int, failures []dml.Result) triggerWriteObserver {
	return func(trigger Trigger, index int, before, after storage.Record) {
		objectName, definition, ok := vm.describeObjectDefinition(after.Object)
		if !ok {
			return
		}
		field, key, _ := upsertMatchField(definition, vm.Org.Namespace, after, externalIDField)
		previous, _ := before.GetField(field)
		if previous.Kind == key.Kind && previous.String == key.String {
			return
		}
		rowIndex := indices[index]
		_, oversized := dml.UpsertTextExternalIDLengthFailure(objectName, field, definition.Fields[field], key)
		if !oversized {
			failures[rowIndex] = dml.Result{}
			return
		}
		message := fmt.Sprintf("%s: data changed by trigger for field %s: data value too large: (value has been hidden)", trigger.Name, field)
		failure := dmlFailure("", message, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
		failure.UpsertCreated = true
		failures[rowIndex] = failure
	}
}

func (vm *VM) validateDatabaseUpsertExternalIDField(records []storage.Record, fieldName string) error {
	seenObjects := make(map[string]bool)
	for _, record := range records {
		objectName, definition, ok := vm.describeObjectDefinition(record.Object)
		if !ok {
			return newExceptionError("System.SObjectException", fmt.Sprintf("Invalid field for upsert, must be an External Id custom or standard indexed field: %s", fieldName))
		}
		if seenObjects[objectName] {
			continue
		}
		seenObjects[objectName] = true
		canonical, found := storage.ResolveFieldName(definition, vm.Org.Namespace, fieldName)
		if !found {
			return newExceptionError("System.SObjectException", fmt.Sprintf("Invalid field for upsert, must be an External Id custom or standard indexed field: %s", fieldName))
		}
		field := definition.Fields[canonical]
		valid := strings.EqualFold(canonical, "Id") || field.ExternalID || field.IDLookup
		if strings.EqualFold(canonical, "Name") && storage.IsCustomSettingDefinition(definition) {
			valid = true
		}
		if !valid {
			return newExceptionError("System.SObjectException", fmt.Sprintf("Invalid field for upsert, must be an External Id custom or standard indexed field: %s", fieldName))
		}
	}
	return nil
}

func (vm *VM) hasWorkflowTaskTriggers() bool {
	return len(vm.triggersForOperation("Task", triggerTimingBefore, "insert")) != 0 ||
		len(vm.triggersForOperation("Task", triggerTimingAfter, "insert")) != 0
}

// A partial save runs its assignment rules before it takes a failed pass back.
//
// NATIVE assignment_save_edge_routes, the outer*_partial methods.
func assignsBeforeRetry(op string, allOrNone bool) bool {
	return !allOrNone && (op == "insert" || op == "update")
}

// NATIVE automation_and_chunk_replay/org.tsv:66-97. The surviving
// interviews finish even when the statement will roll back.
func (vm *VM) flowTurnBeforeRetry(op string, records []storage.Record) bool {
	if op != "update" || len(records) == 0 || !recordsShareSingleObject(records) {
		return false
	}
	definition := vm.Org.Objects[records[0].Object].Definition
	for _, rule := range definition.WorkflowRules {
		if rule.Active && len(rule.Tasks) > 0 && vm.hasWorkflowTaskTriggers() {
			return true
		}
	}
	for _, rule := range definition.FlowRules {
		if rule.Active && strings.EqualFold(rule.TriggerType, "RecordAfterSave") &&
			!strings.EqualFold(rule.ProcessType, "Workflow") && !strings.EqualFold(rule.RecordTriggerType, "Create") {
			return true
		}
	}
	return false
}

// exchangesUniqueAcrossBatches reports whether a row takes a unique value that
// a row of another batch holds before the save.
func (vm *VM) exchangesUniqueAcrossBatches(records []storage.Record, size int) bool {
	object := vm.Org.Objects[records[0].Object]
	for name, field := range object.Definition.Fields {
		if !field.Unique {
			continue
		}
		key := func(record storage.Record) (string, bool) {
			value, ok := record.GetField(name)
			text := strings.ToLower(fmt.Sprint(value))
			return text, ok
		}
		taken := make(map[string]int)
		for i, record := range records {
			if value, ok := key(record); ok {
				taken[value] = i
			}
		}
		if len(taken) == 0 {
			continue
		}
		for j, record := range records {
			_, stored, found := storage.LookupRecordByID(object.Records, record.ID)
			if !found {
				continue
			}
			if value, ok := key(stored); ok {
				if i, ok := taken[value]; ok && i/size != j/size {
					return true
				}
			}
		}
	}
	return false
}

// beforeSaveFlowRefusals runs the flows before the save of each row. A Custom Error
// refuses its own row and the others go on; the result is empty without one. Any
// other error ends the save. ids adds the Id of a stored row to its error; cutText is
// allowFieldTruncation.
// NATIVE flow_before_save_refusal/org.tsv istest 50.0 62.0 67.0 68.0, and rest-org.tsv
// 62.0 68.0. For Apex saved before API 50 the first error ends the save, as in v0.5.4.
func (vm *VM) beforeSaveFlowRefusals(records []storage.Record, ids, cutText bool, result *Result, note func(int, string)) ([]dml.Result, error) {
	if !vm.newRefusals() {
		return nil, vm.applyBeforeSaveFlows(records, result, note)
	}
	if len(records) == 0 {
		return nil, nil
	}
	engine := vm.newDeferredAutomationDMLEngine(result)
	engine.FlowSources = len(records)
	engine.Options.AllowFieldTruncation = cutText
	var failures []dml.Result
	for i := 0; i < len(records); i++ {
		part, err := engine.BeforeSaveFlow(&records[i])
		if part != "" {
			note(i, part)
		}
		if err == nil {
			continue
		}
		failure, custom := dml.FlowCustomErrorFailureResult(err)
		if !custom {
			return nil, err
		}
		if failures == nil {
			failures = make([]dml.Result, len(records))
			for j := range failures {
				failures[j].Success = true
			}
		}
		if dml.FlowRefusesWholeSave(err) {
			first := i
			i = refuseSaveBatch(failures, i, failure)
			for j := first - first%saveBatchSize; ids && j <= i; j++ {
				failures[j].ID = records[j].ID
			}
			continue
		}
		if ids {
			failure.ID = records[i].ID
		}
		failures[i] = failure
	}
	return failures, nil
}

// saveBatchSize is how many records of a statement Salesforce saves together.
const saveBatchSize = 200

// refuseSaveBatch gives every record of the batch of record at its refusal, for a value
// that a flow before the save wrote (dml.FlowRefusesWholeSave), also over a refusal of its
// own. It returns the last record of the batch.
// NATIVE save_ends_values/org.tsv many_first, many_last, pair_nope_fx and pair_fx_nope
// istest 62.0.
func refuseSaveBatch(rows []dml.Result, at int, failure dml.Result) (last int) {
	first := at - at%saveBatchSize
	last = min(first+saveBatchSize, len(rows)) - 1
	for i := first; i <= last; i++ {
		rows[i] = failure
		rows[i].Errors = slices.Clone(failure.Errors)
	}
	return last
}

func (vm *VM) hasBeforeSaveFlowForDML(records []storage.Record) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	for _, objectName := range vm.dmlObjectNames(records) {
		for _, rule := range vm.Org.Objects[objectName].Definition.FlowRules {
			if rule.Active && strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordBeforeSave") {
				return true
			}
		}
	}
	return false
}

func (vm *VM) hasAutomationForDML(records []storage.Record) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	for _, objectName := range vm.dmlObjectNames(records) {
		object, ok := vm.Org.Objects[objectName]
		if !ok {
			continue
		}
		if len(object.Definition.AssignmentRules) > 0 || len(object.Definition.WorkflowRules) > 0 || len(object.Definition.FlowRules) > 0 {
			return true
		}
	}
	return false
}

func (vm *VM) hasSummarySideEffectsForDML(records []storage.Record) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	objects := vm.dmlObjectNameSet(records)
	if len(objects) == 0 {
		return false
	}
	index := vm.summarySideEffectObjectIndex()
	for objectName := range objects {
		if index[objectName] {
			return true
		}
	}
	return false
}

// summarySideEffectObjectCache holds the set of objects whose DML can change a
// roll-up summary, built once for every clone of a primed base. It derives
// only from schema definitions and is valid only for orgs that still carry the
// schema stamp it was created for. PrimeMetadataSchema creates it; clones share
// the pointer; clearMetadataCaches drops it.
type summarySideEffectObjectCache struct {
	stamp   string
	once    sync.Once
	objects map[string]bool
}

func newSummarySideEffectObjectCache(stamp string) *summarySideEffectObjectCache {
	return &summarySideEffectObjectCache{stamp: stamp}
}

// summarySideEffectIndexMemo is the index a VM last used and the schema it
// was built for. A memo with a stamp is valid for any org carrying that stamp
// (the template contract the shared caches use). A memo without one is valid
// only for the same org pointer at the same schema generation.
type summarySideEffectIndexMemo struct {
	objects    map[string]bool
	stamp      string
	org        *storage.OrgState
	generation uint64
}

func (memo *summarySideEffectIndexMemo) validFor(org *storage.OrgState) bool {
	if memo == nil {
		return false
	}
	stamp := strings.TrimSpace(org.RuntimeSchemaStamp)
	if memo.stamp != "" {
		return stamp == memo.stamp
	}
	return stamp == "" && memo.org == org && memo.generation == org.SchemaGeneration()
}

// summarySideEffectObjectIndex validates the cached index on every return
// and rebuilds it when the installed org's schema changed. The shared cache
// supplies the index only while the org carries the stamp it was created for;
// a clone whose definitions changed (the mutable-definition path clears the
// org stamp) builds privately and never builds or reads the shared one.
func (vm *VM) summarySideEffectObjectIndex() map[string]bool {
	vm.ensureMetadataCacheGeneration()
	if vm == nil || vm.Org == nil {
		return nil
	}
	if memo := vm.summarySideEffectIndex; memo.validFor(vm.Org) {
		return memo.objects
	}
	stamp := strings.TrimSpace(vm.Org.RuntimeSchemaStamp)
	memo := &summarySideEffectIndexMemo{stamp: stamp}
	if shared := vm.summarySideEffectObjects; shared != nil && shared.stamp != "" && stamp == shared.stamp {
		shared.once.Do(func() {
			shared.objects = vm.buildSummarySideEffectObjectIndex()
		})
		memo.objects = shared.objects
	} else {
		memo.objects = vm.buildSummarySideEffectObjectIndex()
		if stamp == "" {
			memo.org = vm.Org
			memo.generation = vm.Org.SchemaGeneration()
		}
	}
	vm.summarySideEffectIndex = memo
	return memo.objects
}

func (vm *VM) buildSummarySideEffectObjectIndex() map[string]bool {
	engine := dml.Engine{Org: vm.Org, SummaryByChild: vm.dmlSummaryByChild}
	return engine.SummaryChildren()
}

func (vm *VM) dmlObjectNameSet(records []storage.Record) map[string]bool {
	names := vm.dmlObjectNames(records)
	out := make(map[string]bool, len(names))
	for _, name := range names {
		out[strings.ToLower(name)] = true
	}
	return out
}

func (vm *VM) dmlObjectNames(records []storage.Record) []string {
	if vm == nil || vm.Org == nil {
		return nil
	}
	seen := make(map[string]bool, len(records))
	names := make([]string, 0, len(records))
	for _, record := range records {
		objectName := strings.TrimSpace(record.Object)
		if objectName == "" {
			continue
		}
		if resolved, ok := vm.resolveObjectName(objectName); ok {
			objectName = resolved
		}
		key := strings.ToLower(objectName)
		if seen[key] {
			continue
		}
		seen[key] = true
		names = append(names, objectName)
	}
	return names
}

func preserveReadOnlyCalculatedFields(definition storage.ObjectDefinition, record *storage.Record, stored storage.Record) {
	if record == nil {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	for fieldName, field := range definition.Fields {
		if field.Type != storage.FieldCalculated && field.Type != storage.FieldSummary && strings.TrimSpace(field.Formula) == "" {
			continue
		}
		if value, ok := stored.GetField(fieldName); ok {
			record.Fields[fieldName] = value.Clone()
			continue
		}
		deleteCaseInsensitiveVMStorageField(record.Fields, fieldName)
	}
}

func groupedDMLInputs(records, before []storage.Record, kinds []string, want string) ([]storage.Record, []storage.Record, []int) {
	groupRecords := make([]storage.Record, 0, len(records))
	groupBefore := make([]storage.Record, 0, len(before))
	indices := make([]int, 0, len(records))
	for i, kind := range kinds {
		if kind != want {
			continue
		}
		groupRecords = append(groupRecords, records[i])
		if i < len(before) {
			groupBefore = append(groupBefore, before[i])
		}
		indices = append(indices, i)
	}
	return groupRecords, groupBefore, indices
}

func successfulGroupedDMLInputs(records, before []storage.Record, results []dml.Result, kinds []string, want string) ([]storage.Record, []storage.Record, []dml.Result, []int) {
	groupRecords := make([]storage.Record, 0, len(records))
	groupBefore := make([]storage.Record, 0, len(before))
	groupResults := make([]dml.Result, 0, len(results))
	indices := make([]int, 0, len(records))
	for i, kind := range kinds {
		if kind != want || i >= len(results) || !results[i].Success {
			continue
		}
		groupRecords = append(groupRecords, records[i])
		if i < len(before) {
			groupBefore = append(groupBefore, before[i])
		}
		groupResults = append(groupResults, results[i])
		indices = append(indices, i)
	}
	return groupRecords, groupBefore, groupResults, indices
}

func filterUpsertInputs(records, before []storage.Record, targets []*Value, kinds []string, failures []dml.Result) ([]storage.Record, []storage.Record, []*Value, []string) {
	filteredRecords := make([]storage.Record, 0, len(records))
	filteredBefore := make([]storage.Record, 0, len(before))
	filteredTargets := make([]*Value, 0, len(targets))
	filteredKinds := make([]string, 0, len(kinds))
	for i, record := range records {
		if i < len(failures) && !failures[i].Success && failures[i].Error != "" {
			continue
		}
		filteredRecords = append(filteredRecords, record)
		if i < len(before) {
			filteredBefore = append(filteredBefore, before[i])
		}
		if i < len(targets) {
			filteredTargets = append(filteredTargets, targets[i])
		}
		if i < len(kinds) {
			filteredKinds = append(filteredKinds, kinds[i])
		}
	}
	return filteredRecords, filteredBefore, filteredTargets, filteredKinds
}

type mixedDMLState struct {
	setup, nonSetup             bool
	setupObject, nonSetupObject string
	newAdminPermissionSetID     string
}

func mixedDMLRowFailure(record storage.Record, err error) dml.Result {
	message := err.Error()
	if thrown, ok := err.(*apexThrowError); ok {
		message = exceptionMessage(thrown.value)
	}
	return dml.Result{ID: record.ID, Error: message, StatusCode: "MIXED_DML_OPERATION"}
}

func (vm *VM) beginMixedDMLTransaction() func() {
	parent := vm.mixedDML
	context := vm.testContext
	var setup, nonSetup bool
	if context != nil {
		setup, nonSetup = context.SetupDML, context.NonSetupDML
		context.SetupDML, context.NonSetupDML = false, false
	}
	vm.mixedDML = mixedDMLState{}
	return func() {
		vm.mixedDML = parent
		if context != nil {
			context.SetupDML, context.NonSetupDML = setup, nonSetup
		}
	}
}

func (vm *VM) checkMixedDML(operation string, records []storage.Record) error {
	if vm.testContext == nil {
		// Limit anonymous checking to the captured DML operations. Record
		// actions retain their pre-existing test-context boundary only.
		switch operation {
		case "insert", "update", "upsert", "delete", "undelete", "merge":
		default:
			return nil
		}
	}
	if vm.testContext != nil && vm.testContext.RunAsDepth > 0 {
		return nil
	}
	// The capture has one initial permission assignment followed only by
	// Account work. A later setup mutation leaves that observed sequence.
	if vm.mixedDML.newAdminPermissionSetID != "" {
		for _, record := range records {
			if !strings.EqualFold(record.Object, "Account") {
				vm.mixedDML.newAdminPermissionSetID = ""
				break
			}
		}
	}
	next := vm.mixedDML
	if vm.testContext != nil {
		next.setup = next.setup || vm.testContext.SetupDML
		next.nonSetup = next.nonSetup || vm.testContext.NonSetupDML
	}
	// The administrator capture assigns one set at the start of a test
	// transaction. Its field grant is not yet effective on the captured
	// default-mode Account DML and query routes.
	if vm.testContext != nil && vm.testContext.RunAsDepth == 0 && vm.currentSourceExecutionPolicy().APIVersion == "67.0" && operation == "insert" && len(records) == 1 && !next.setup && !next.nonSetup && strings.EqualFold(records[0].Object, "PermissionSetAssignment") && vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" {
		assignee, assigneeOK := records[0].GetField("AssigneeId")
		set, setOK := records[0].GetField("PermissionSetId")
		if assigneeOK && setOK && storage.IDsEqual(storage.ID(storageValueIDText(assignee)), storage.ID(vm.currentUserID())) {
			setID := vm.canonicalPermissionSetKey(storageValueIDText(set))
			if setID != "" && vm.capturedAdminAssignmentSet(setID) {
				alreadyAssigned := false
				for _, source := range vm.assignedPermissionSources(vm.currentUserID()) {
					alreadyAssigned = alreadyAssigned || storage.IDsEqual(storage.ID(source.ID), storage.ID(setID))
				}
				if !alreadyAssigned {
					next.newAdminPermissionSetID = setID
				}
			}
		}
	}
	for index, record := range records {
		// The Apex Developer Guide permits Group insert/update alongside
		// other sObjects (apex_dml_non_mix_sobjects.htm). These operations
		// neither introduce nor clear the transaction's mixed-DML state.
		if (operation == "insert" || operation == "update") && strings.EqualFold(record.Object, "Group") {
			continue
		}
		kind := mixedDMLRecordKind(record)
		messagingSetupInsert := operation == "insert" &&
			(strings.EqualFold(record.Object, "MessagingChannel") || strings.EqualFold(record.Object, "MessagingChannelUsage"))
		if messagingSetupInsert || (operation == "insert" && strings.EqualFold(record.Object, "QueueSobject")) {
			// Native captures classify both channel and usage inserts as setup
			// DML. The classification precedes channel feature validation.
			kind = "setup"
		}
		if strings.EqualFold(record.Object, "GroupMember") {
			switch operation {
			case "insert":
				// Native membership inserts classify as setup work.
				kind = "setup"
			case "delete":
				// Native membership deletes neither introduce nor clear
				// the transaction's mixed-DML state.
				continue
			}
		}
		switch kind {
		case "setup":
			next.setup = true
			if next.setupObject == "" {
				next.setupObject = record.Object
			}
		case "nonsetup":
			next.nonSetup = true
			if next.nonSetupObject == "" {
				next.nonSetupObject = record.Object
			}
		}
		if !next.setup || !next.nonSetup {
			continue
		}
		message := "Mixed DML operation detected; wrap supported setup/non-setup test work in System.runAs"
		exception := Object("DmlException")
		if operation == "insert" {
			original := next.setupObject
			if kind == "setup" {
				original = next.nonSetupObject
			}
			message = fmt.Sprintf("Insert failed. First exception on row %d; first error: MIXED_DML_OPERATION, DML operation on setup object is not permitted after you have updated a non-setup object (or vice versa): %s, original object: %s: []", index, record.Object, original)
			// A bulk role insert following non-setup work reports a separate
			// row error for each role, including its index in the DML list.
			if strings.EqualFold(record.Object, "UserRole") {
				failures := make([]dml.Result, 0, len(records)-index)
				for _, row := range records[index:] {
					if !strings.EqualFold(row.Object, record.Object) {
						break
					}
					failures = append(failures, dml.Result{Error: message, StatusCode: "MIXED_DML_OPERATION"})
				}
				details := dmlExceptionErrorDetails(failures, nil)
				for i := range details.Coll.GetList() {
					details.Coll.GetList()[i].Fields["index"] = Int(int64(index + i))
				}
				exception.Fields["__dmlErrors"] = details
			} else if len(records) == 1 || messagingSetupInsert || strings.EqualFold(original, "MessagingChannel") {
				details := dmlExceptionErrorDetails([]dml.Result{{Error: message, StatusCode: "MIXED_DML_OPERATION"}}, nil)
				details.Coll.GetList()[0].Fields["index"] = Int(int64(index))
				exception.Fields["__dmlErrors"] = details
			}
		}
		exception.Fields["message"] = String(message)
		return &apexThrowError{value: exception}
	}
	vm.mixedDML = next
	if vm.testContext != nil {
		vm.testContext.SetupDML = next.setup
		vm.testContext.NonSetupDML = next.nonSetup
	}
	return nil
}

func (vm *VM) recordFromValue(value *Value) (storage.Record, error) {
	return vm.convertSObjectRecord(value, false)
}

func (vm *VM) convertSObjectRecord(value *Value, forDML bool) (storage.Record, error) {
	return (&parentLookup{VM: vm}).convertSObjectRecord(value, forDML)
}

func (vm *parentLookup) convertSObjectRecord(value *Value, forDML bool) (storage.Record, error) {
	if value.Kind == ValueNull {
		return storage.Record{}, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
	}
	if value.Kind != ValueObject {
		return storage.Record{}, fmt.Errorf("DML requires sObject value, got %s", value.Kind)
	}
	if reason, ok := sobjectReadOnlyReason(*value); ok {
		return storage.Record{}, fmt.Errorf("DML cannot modify read-only %s", reason)
	}
	objectType := value.Type
	var definition storage.ObjectDefinition
	sourceKeyPrefix := ""
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectType); ok {
			objectType = canonical
			sourceDefinition := vm.Org.Objects[canonical].Definition
			sourceKeyPrefix = sourceDefinition.KeyPrefix
			definition = vm.describePreparedDefinition(canonical, sourceDefinition)
		}
	}
	record := storage.Record{
		Object:        objectType,
		Fields:        make(map[string]storage.Value),
		ExplicitNulls: make(map[string]bool),
	}
	recordExplicitFields := make(map[string]bool)
	recordFieldsByAlias := make(map[string]string)
	recordFieldSourceByAlias := make(map[string]string)
	if id := sObjectIDFromFields(value.Fields); id != "" {
		_, queried := value.Fields[sobjectQueriedFieldsField]
		if queried || isExplicitSObjectField(*value, "Id") || sourceKeyPrefix == "" || strings.HasPrefix(string(id), sourceKeyPrefix) {
			record.ID = id
		}
	}
	var namespaceTwins map[string]struct{}
	twinsChecked := false
	for field, fieldValue := range value.Fields {
		if isInternalSObjectField(field) || isDefaultedSObjectField(*value, field) {
			continue
		}
		if strings.EqualFold(field, "Id") {
			continue
		}
		if strings.Contains(field, ".") && !isExplicitSObjectField(*value, field) {
			continue
		}
		if strings.EqualFold(field, "OwnerId") {
			if !isExplicitSObjectField(*value, field) && !isExplicitSObjectField(*value, "OwnerId") {
				continue
			}
			converted, err := storageValueFromVM(fieldValue)
			if err != nil {
				return storage.Record{}, fmt.Errorf("%s.%s: %w", value.Type, field, err)
			}
			if ownerID := storageIDFromValue(converted); ownerID != "" {
				record.System.OwnerID = ownerID
			}
			continue
		}
		canonicalField := field
		if definition.APIName != "" {
			if resolved, ok := vm.resolveFieldName(definition, field); ok {
				canonicalField = resolved
			}
		}
		explicitField := isExplicitSObjectField(*value, field) || sObjectCanonicalFieldExplicitOnValue(*value, field, canonicalField)
		// A null currency FORMAT projection displays as text but supplies no DML field value.
		if fieldValue.soqlEmptyCurrencyDisplay && !explicitField &&
			!isUserSetSObjectFieldAlias(*value, field) && !isUserSetSObjectFieldAlias(*value, canonicalField) {
			continue
		}
		// A queried person Account Name is a projection, not an assignment.
		// Keep explicit same-value assignments for the native rejection path.
		if record.ID != "" && strings.EqualFold(objectType, "Account") && strings.EqualFold(canonicalField, "Name") &&
			vm.queriedSObjectFieldsIncludes(*value, canonicalField) && !isUserSetSObjectFieldAlias(*value, field) && !isUserSetSObjectFieldAlias(*value, canonicalField) {
			if old, found := vm.findOrgRecord(objectType, record.ID); found {
				if person, present := old.GetField("IsPersonAccount"); present && person.Kind == storage.ValueBoolean && person.Boolean {
					record.MarkDMLNameUnassigned()
				}
			}
		}
		if !explicitField && isTriggerSObject(*value) && strings.EqualFold(canonicalField, "RecordTypeId") {
			explicitField = true
		}
		if forDML && !explicitField && isImplicitCapturedInsertDefault(*value, field) {
			continue
		}
		if definition.APIName != "" && !explicitField && vmImplicitGeneratedFieldValue(canonicalField, fieldValue) {
			continue
		}
		if definition.APIName != "" && !explicitField && fieldValue.Kind == ValueNull {
			continue
		}
		if isSObjectSystemField(field) || isSObjectSystemField(canonicalField) {
			if !explicitField {
				continue
			}
		}
		if definition.APIName != "" {
			if fieldDef, ok := definition.Fields[canonicalField]; ok && vmCalculatedOrSummaryField(fieldDef) &&
				!isUserSetSObjectField(*value, field) && !isUserSetSObjectField(*value, canonicalField) {
				continue
			}
			if fieldDef, ok := definition.Fields[canonicalField]; ok && vmImplicitDMLFieldForOperation(fieldDef, record.ID == "") {
				if !explicitField || vmImplicitDMLFieldDefaultValue(fieldDef, fieldValue) {
					continue
				}
			}
			if fieldDef, ok := definition.Fields[canonicalField]; ok && record.ID != "" && !explicitField &&
				!storage.FieldFlagValue(fieldDef.Updateable, true) {
				continue
			}
		}
		if fieldValue.Kind == ValueList && vm.isChildRelationshipField(definition, field) {
			continue
		}
		if fieldValue.Kind == ValueObject && !strings.EqualFold(fieldValue.Type, "Id") && vm.isParentRelationshipField(definition, field) {
			if lookupField, ok := vm.parentRelationshipField(objectType, field); ok {
				if forDML && vm.savedParentIsIgnored(objectType, lookupField, fieldValue) {
					continue
				}
				if parentRecord, ok, err := vm.parentRelationshipRecordFromValue(fieldValue, []uint64{value.Ref}); err != nil {
					return storage.Record{}, err
				} else if ok {
					vm.storeParentRelationshipRecord(&record, definition, lookupField, field, parentRecord)
				}
				if !recordHasFieldAlias(record, lookupField) && !recordHasExplicitNullAlias(record, lookupField) {
					if parentID := sObjectIDFromFields(fieldValue.Fields); parentID != "" {
						record.Fields[lookupField] = storage.IDValue(parentID)
					} else if parentID, err := vm.resolveParentRelationshipReferenceID(nil, fieldValue); err != nil {
						return storage.Record{}, err
					} else if parentID != "" {
						record.Fields[lookupField] = storage.IDValue(parentID)
					}
				}
			}
			continue
		}
		if fieldValue.Kind == ValueNull && vm.isParentRelationshipField(definition, field) {
			if definition.APIName == "" {
				continue
			}
			if _, ok := definition.Fields[canonicalField]; !ok {
				continue
			}
		}
		// Function aliases are readable query projections, not stored fields.
		// Authored fields still reach DML validation, even on queried records.
		if definition.APIName != "" {
			if _, known := definition.Fields[canonicalField]; !known &&
				vm.queriedSObjectFieldsIncludes(*value, field) && !explicitField &&
				!isUserSetSObjectFieldAlias(*value, field) && !isUserSetSObjectFieldAlias(*value, canonicalField) {
				continue
			}
		}
		// A queried Address compound reads from its stored components and is
		// never stored itself: update keeps those components and insert of a
		// clone drops the compound (address_location_review DML_* native rows).
		if fieldValue.Kind == ValueObject && definition.APIName != "" {
			if fieldDef, ok := definition.Fields[canonicalField]; ok && fieldDef.Type == storage.FieldAddress {
				continue
			}
		}
		converted, err := storageValueFromVM(fieldValue)
		if definition.APIName != "" {
			if fieldDef, ok := definition.Fields[canonicalField]; ok {
				converted, err = storageValueFromVMForField(fieldValue, fieldDef)
			}
		}
		if err != nil {
			return storage.Record{}, fmt.Errorf("%s.%s: %w", value.Type, field, err)
		}
		baseField := storage.StripAnyNamespaceToken(canonicalField)
		// Unqualified non-null fields keep the same alias key whether or not
		// a twin exists. Defer the record-wide twin scan until a qualified
		// field or a null needs that distinction.
		if !twinsChecked && (baseField != canonicalField || converted.Kind == storage.ValueNull) {
			namespaceTwins = sObjectNamespaceTwinFields(value.Fields, definition)
			twinsChecked = true
		}
		aliasKey := strings.ToLower(baseField)
		if namespaceTwins != nil {
			if qualifiedKey := strings.ToLower(canonicalField); qualifiedKey != aliasKey {
				if _, twin := namespaceTwins[qualifiedKey]; twin {
					aliasKey = qualifiedKey
				}
			}
		}
		if converted.Kind == storage.ValueNull {
			if previousField, exists := recordFieldsByAlias[aliasKey]; exists {
				userSetField := isUserSetSObjectFieldAlias(*value, field) || isUserSetSObjectFieldAlias(*value, canonicalField)
				if !explicitField || !userSetField {
					if _, hasNonNull := record.Fields[previousField]; hasNonNull {
						continue
					}
				}
				if recordExplicitFields[aliasKey] && !explicitField {
					continue
				}
				if recordExplicitFields[aliasKey] && explicitField && !sObjectRecordFieldSourcePreferred(field, recordFieldSourceByAlias[aliasKey], canonicalField, vm.OrgNamespace()) {
					continue
				}
				if previousField != canonicalField {
					delete(record.Fields, previousField)
					delete(record.ExplicitNulls, previousField)
				}
			}
			if isUserSetSObjectFieldAlias(*value, field) || isUserSetSObjectFieldAlias(*value, canonicalField) {
				if _, twin := namespaceTwins[strings.ToLower(canonicalField)]; twin {
					delete(record.Fields, canonicalField)
				} else {
					deleteRecordFieldAliases(&record, canonicalField)
				}
			}
			record.ExplicitNulls[canonicalField] = true
			recordFieldsByAlias[aliasKey] = canonicalField
			recordExplicitFields[aliasKey] = explicitField
			recordFieldSourceByAlias[aliasKey] = field
		} else {
			if previousField, exists := recordFieldsByAlias[aliasKey]; exists {
				previousSource := recordFieldSourceByAlias[aliasKey]
				if record.ExplicitNulls[previousField] {
					previousUserSet := isUserSetSObjectFieldAlias(*value, previousSource) || isUserSetSObjectFieldAlias(*value, previousField)
					if previousUserSet {
						continue
					}
				} else {
					if recordExplicitFields[aliasKey] && !explicitField {
						continue
					}
					if recordExplicitFields[aliasKey] && explicitField && !sObjectRecordFieldSourcePreferred(field, previousSource, canonicalField, vm.OrgNamespace()) {
						continue
					}
				}
				if previousField != canonicalField {
					delete(record.Fields, previousField)
					delete(record.ExplicitNulls, previousField)
				}
			}
			record.Fields[canonicalField] = converted
			recordFieldsByAlias[aliasKey] = canonicalField
			recordExplicitFields[aliasKey] = explicitField
			recordFieldSourceByAlias[aliasKey] = field
		}
	}
	vm.captureLoadedReferenceInput(*value, &record)
	return record, nil
}

// within holds the records that value was reached through. Records can name each
// other: a parent that is met again is left out of the record that names it.
func (vm *parentLookup) parentRelationshipRecordFromValue(value Value, within []uint64) (storage.Record, bool, error) {
	if value.Kind != ValueObject || strings.EqualFold(value.Type, "Id") {
		return storage.Record{}, false, nil
	}
	if value.Ref != 0 {
		if slices.Contains(within, value.Ref) {
			return storage.Record{}, false, nil
		}
		within = append(within, value.Ref)
	}
	objectType := value.Type
	var definition storage.ObjectDefinition
	if vm != nil && vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectType); ok {
			objectType = canonical
			definition = vm.describePreparedDefinition(canonical, vm.Org.Objects[canonical].Definition)
		}
	}
	record := storage.Record{
		Object:        objectType,
		Fields:        make(map[string]storage.Value),
		ExplicitNulls: make(map[string]bool),
	}
	if id := sObjectIDFromFields(value.Fields); id != "" {
		record.ID = id
	}
	for field, fieldValue := range value.Fields {
		if isInternalSObjectField(field) || strings.EqualFold(field, "Id") {
			continue
		}
		if strings.Contains(field, ".") && !isExplicitSObjectField(value, field) {
			continue
		}
		canonicalField := field
		if definition.APIName != "" {
			if resolved, ok := vm.resolveFieldName(definition, field); ok {
				canonicalField = resolved
			}
		}
		if fieldValue.Kind == ValueList && definition.APIName != "" && vm.isChildRelationshipField(definition, field) {
			continue
		}
		if fieldValue.Kind == ValueObject && !strings.EqualFold(fieldValue.Type, "Id") && vm.isParentRelationshipField(definition, field) {
			if lookupField, ok := vm.parentRelationshipField(objectType, field); ok {
				if parentRecord, ok, err := vm.parentRelationshipRecordFromValue(fieldValue, within); err != nil {
					return storage.Record{}, false, err
				} else if ok {
					vm.storeParentRelationshipRecord(&record, definition, lookupField, field, parentRecord)
				}
				if !recordHasFieldAlias(record, lookupField) && !recordHasExplicitNullAlias(record, lookupField) {
					if parentID := sObjectIDFromFields(fieldValue.Fields); parentID != "" {
						record.Fields[lookupField] = storage.IDValue(parentID)
					} else if parentID, err := vm.resolveParentRelationshipReferenceID(nil, fieldValue); err != nil {
						return storage.Record{}, false, err
					} else if parentID != "" {
						record.Fields[lookupField] = storage.IDValue(parentID)
					}
				}
			}
			continue
		}
		if fieldValue.Kind == ValueObject || fieldValue.Kind == ValueList {
			continue
		}
		converted, err := storageValueFromVM(fieldValue)
		if definition.APIName != "" {
			if fieldDef, ok := definition.Fields[canonicalField]; ok {
				converted, err = storageValueFromVMForField(fieldValue, fieldDef)
			}
		}
		if err != nil {
			return storage.Record{}, false, fmt.Errorf("%s.%s: %w", value.Type, field, err)
		}
		if converted.Kind == storage.ValueNull {
			record.ExplicitNulls[canonicalField] = true
			delete(record.Fields, canonicalField)
		} else {
			record.Fields[canonicalField] = converted
			delete(record.ExplicitNulls, canonicalField)
		}
	}
	return record, true, nil
}

func (vm *VM) storeParentRelationshipRecord(record *storage.Record, definition storage.ObjectDefinition, lookupField, relationship string, parent storage.Record) {
	if record == nil {
		return
	}
	if record.ParentRelationships == nil {
		record.ParentRelationships = make(map[string]storage.Record)
	}
	for _, name := range vm.parentRelationshipStorageNames(definition, lookupField, relationship) {
		if strings.TrimSpace(name) == "" {
			continue
		}
		record.ParentRelationships[name] = parent.Clone()
	}
}

func (vm *VM) parentRelationshipStorageNames(definition storage.ObjectDefinition, lookupField, relationship string) []string {
	names := []string{relationship}
	if parentRelationship, ok := vm.parentRelationshipNameForField(definition, lookupField); ok {
		names = append(names, parentRelationship)
	}
	if derived := lookupFieldRelationshipName(lookupField); derived != "" {
		names = append(names, derived)
	}
	return names
}

func (vm *VM) OrgNamespace() string {
	if vm == nil || vm.Org == nil {
		return ""
	}
	return vm.Org.Namespace
}

func sObjectRecordFieldSourcePreferred(current, previous, canonical, namespace string) bool {
	if strings.TrimSpace(previous) == "" || strings.EqualFold(current, previous) {
		return true
	}
	if namespace != "" && strings.EqualFold(previous, canonical) &&
		strings.EqualFold(current, storage.StripNamespaceToken(namespace, canonical)) {
		return true
	}
	if namespace != "" && strings.EqualFold(current, canonical) &&
		strings.EqualFold(previous, storage.StripNamespaceToken(namespace, canonical)) {
		return false
	}
	return true
}

// Keep separate DML keys for declared fields with the same short name.
// A sibling can be local (managed_set_options_standard) or from another package.
func sObjectNamespaceTwinFields(fields map[string]Value, definition storage.ObjectDefinition) map[string]struct{} {
	if len(definition.Fields) == 0 {
		return nil
	}
	var twins map[string]struct{}
	firstPackage := make(map[string]string)
	for key := range fields {
		first := strings.Index(key, "__")
		if first <= 0 || !strings.Contains(key[first+2:], "__") {
			continue
		}
		base := storage.StripAnyNamespaceToken(key)
		if base == key {
			continue
		}
		qualified, ok := definition.Fields[key]
		if !ok {
			continue
		}
		sibling := base
		other, ok := definition.Fields[base]
		if !ok {
			short := strings.ToLower(base)
			sibling = firstPackage[short]
			if sibling == "" {
				firstPackage[short] = key
				continue
			}
			other = definition.Fields[sibling]
		}
		if strings.EqualFold(other.APIName, qualified.APIName) {
			continue
		}
		if twins == nil {
			twins = make(map[string]struct{}, 2)
		}
		twins[strings.ToLower(key)] = struct{}{}
		twins[strings.ToLower(sibling)] = struct{}{}
	}
	return twins
}

func sObjectRecordFieldAliasKey(field string) string {
	return strings.ToLower(storage.StripAnyNamespaceToken(field))
}

func recordHasFieldAlias(record storage.Record, field string) bool {
	if _, ok := record.GetField(field); ok {
		return true
	}
	if record.Fields == nil || strings.TrimSpace(field) == "" {
		return false
	}
	wanted := sObjectRecordFieldAliasKey(field)
	for key := range record.Fields {
		if sObjectRecordFieldAliasKey(key) == wanted {
			return true
		}
	}
	return false
}

func recordHasExplicitNullAlias(record storage.Record, field string) bool {
	if record.HasExplicitNull(field) {
		return true
	}
	if record.ExplicitNulls == nil || strings.TrimSpace(field) == "" {
		return false
	}
	wanted := sObjectRecordFieldAliasKey(field)
	for key, value := range record.ExplicitNulls {
		if value && sObjectRecordFieldAliasKey(key) == wanted {
			return true
		}
	}
	return false
}

func deleteRecordFieldAliases(record *storage.Record, field string) {
	if record == nil || record.Fields == nil || strings.TrimSpace(field) == "" {
		return
	}
	wanted := sObjectRecordFieldAliasKey(field)
	for key := range record.Fields {
		if sObjectRecordFieldAliasKey(key) == wanted {
			delete(record.Fields, key)
		}
	}
}

func isUserSetSObjectFieldAlias(value Value, field string) bool {
	if isUserSetSObjectField(value, field) {
		return true
	}
	if value.Fields == nil || strings.TrimSpace(field) == "" {
		return false
	}
	selected, ok := value.Fields[sobjectUserSetFieldsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	wanted := sObjectRecordFieldAliasKey(field)
	for _, key := range selected.Coll.GetMapKeys() {
		if key.Kind == ValueString && sObjectRecordFieldAliasKey(key.Text) == wanted {
			return true
		}
	}
	return false
}

func sObjectCanonicalFieldExplicitOnValue(value Value, field, canonicalField string) bool {
	if !isExplicitSObjectField(value, canonicalField) {
		return false
	}
	if strings.EqualFold(field, canonicalField) {
		return true
	}
	actual, _, ok := objectFieldValue(value, canonicalField)
	if !ok {
		return true
	}
	return strings.EqualFold(actual, field)
}

func (vm *parentLookup) resolveSameBatchParentRelationships(records []storage.Record, targets []*Value) error {
	if vm == nil || vm.Org == nil || len(records) == 0 || len(targets) == 0 {
		return nil
	}
	for i := range records {
		if i >= len(targets) || targets[i] == nil || targets[i].Kind != ValueObject {
			continue
		}
		target := targets[i]
		for relationship, parent := range target.Fields {
			lookupField, ok := vm.unresolvedDMLParentLookup(records[i], relationship, parent)
			if !ok {
				continue
			}
			parentID, err := vm.resolveParentRelationshipReferenceID(records, parent)
			if err != nil {
				return err
			}
			if parentID == "" {
				continue
			}
			if records[i].Fields == nil {
				records[i].Fields = make(map[string]storage.Value)
			}
			records[i].Fields[lookupField] = storage.IDValue(parentID)
		}
	}
	return nil
}

func (vm *VM) unresolvedDMLParentLookup(record storage.Record, relationship string, parent Value) (string, bool) {
	if isInternalSObjectField(relationship) || parent.Kind != ValueObject || strings.EqualFold(parent.Type, "Id") {
		return "", false
	}
	lookup, ok := vm.parentRelationshipField(record.Object, relationship)
	if !ok || recordHasFieldAlias(record, lookup) || recordHasExplicitNullAlias(record, lookup) || vm.savedParentIsIgnored(record.Object, lookup, parent) {
		return "", false
	}
	return lookup, true
}

func (vm *VM) resolveParentRelationshipReferenceID(records []storage.Record, parent Value) (storage.ID, error) {
	return (&parentLookup{VM: vm}).resolveParentRelationshipReferenceID(records, parent)
}

func (vm *parentLookup) resolveParentRelationshipReferenceID(records []storage.Record, parent Value) (storage.ID, error) {
	i, id, _, err := vm.parentReference(records, parent)
	if i < 0 || err != nil {
		return id, err
	}
	if records[i].ID == "" {
		return vm.assignPendingInsertID(&records[i])
	}
	return records[i].ID, nil
}

// parentReference finds what a parent record names: a row of the same save by
// its index, or a stored record by its Id, with the index -1. An ambiguous
// external Id stays unresolved until the save can report a row error.
func (vm *parentLookup) parentReference(records []storage.Record, parent Value) (int, storage.ID, []string, error) {
	if id := sObjectIDFromFields(parent.Fields); id != "" {
		return -1, id, nil, nil
	}
	parentObjectName := parent.Type
	parentObject, ok := vm.objectState(parentObjectName)
	if !ok {
		return -1, "", nil, nil
	}
	for fieldName, fieldValue := range parent.Fields {
		if isInternalSObjectField(fieldName) || strings.EqualFold(fieldName, "Id") || fieldValue.Kind == ValueNull {
			continue
		}
		canonicalField := fieldName
		if resolved, ok := vm.resolveFieldName(parentObject.Definition, fieldName); ok {
			canonicalField = resolved
		}
		fieldDef, ok := parentObject.Definition.Fields[canonicalField]
		// A standard idLookup key can name one stored parent.
		// NATIVE parent_key_more/org.tsv:34-37,86-93,102-109,142-145,194-201,210-217
		lookupOnly := !parentRelationshipReferenceFieldCanMatch(fieldDef)
		if !ok || lookupOnly && (!standardParentKey(fieldDef) || !onlyFieldPopulated(parent, fieldName)) {
			continue
		}
		lookupValue, err := storageValueFromVMForField(fieldValue, fieldDef)
		if err != nil {
			return -1, "", nil, fmt.Errorf("%s.%s: %w", parent.Type, fieldName, err)
		}
		if lookupValue.Kind == storage.ValueNull {
			continue
		}
		if vm.traceOnly {
			continue
		}
		matches := vm.storedMatches(parentObject, canonicalField, fieldDef, lookupValue)
		if len(matches) > 1 && vm.newRefusals() && (lookupOnly || fieldDef.ExternalID && !fieldDef.Unique && onlyFieldPopulated(parent, fieldName)) {
			ids := make([]string, len(matches))
			for j, id := range matches {
				ids[j] = apexIDTo18(string(id))
			}
			vm.ambiguous = true
			return -1, "", ids, nil
		}
		if lookupOnly {
			if len(matches) == 1 {
				return -1, matches[0], nil, nil
			}
			continue
		}
		key := dml.NewUpsertKey(canonicalField, fieldDef, lookupValue)
		for i := range records {
			if !strings.EqualFold(records[i].Object, parentObject.Definition.APIName) {
				continue
			}
			recordValue, ok := records[i].GetField(canonicalField)
			if !ok || !key.Same(dml.NewUpsertKey(canonicalField, fieldDef, recordValue)) {
				continue
			}
			return i, "", nil, nil
		}
		if len(matches) > 0 {
			return -1, matches[0], nil, nil
		}
	}
	return -1, "", nil, nil
}

func parentRelationshipReferenceFieldCanMatch(field storage.Field) bool {
	if field.ExternalID {
		return true
	}
	if isNameFieldDescribe(field) && field.Type == storage.FieldString && !field.AutoNumber {
		return true
	}
	return false
}

func (vm *VM) objectState(objectName string) (storage.ObjectState, bool) {
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" {
		return storage.ObjectState{}, false
	}
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	if ok && storage.StandardObjectFieldsNeedWrite(object.Definition) {
		object.Definition = object.Definition.Clone()
		storage.EnsureStandardObjectFields(&object.Definition)
		vm.Org.Objects[objectName] = object
	}
	return object, ok
}

// Reserve the storage Id for a relationship in this save. The caller waits
// for the statement result.
func (vm *VM) assignPendingInsertID(record *storage.Record) (storage.ID, error) {
	if vm == nil || vm.Org == nil || record == nil {
		return "", fmt.Errorf("DML requires org state")
	}
	if record.ID != "" {
		return record.ID, nil
	}
	objectName := record.Object
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
		record.Object = canonical
	}
	engine := dml.NewEngine(vm.Org)
	id, err := engine.IDs.Next(objectName)
	if err != nil {
		return "", err
	}
	record.ID = id
	if vm.Org.IDSequences == nil {
		vm.Org.IDSequences = make(map[string]uint64)
	}
	for object, sequence := range engine.IDs.Sequences {
		vm.Org.IDSequences[object] = sequence
	}
	return id, nil
}

func (vm *VM) isParentRelationshipField(definition storage.ObjectDefinition, field string) bool {
	if vm == nil || vm.Org == nil || definition.APIName == "" || strings.TrimSpace(field) == "" {
		return false
	}
	if strings.EqualFold(field, "UserRecordAccess") && storage.SupportsUserRecordAccessRelationship(definition.APIName) {
		return true
	}
	return vm.namesParent(&definition, field)
}

func vmFieldIsReference(field storage.Field) bool {
	if field.Type == storage.FieldReference || len(field.ReferenceTo) > 0 {
		return true
	}
	typeName := strings.TrimSpace(string(field.Type))
	if isASCII(typeName) {
		switch len(typeName) {
		case len("lookup"), len("masterdetail"), len("metadatarelationship"):
		default:
			return false
		}
	}
	switch strings.ToLower(typeName) {
	case "lookup", "masterdetail", "metadatarelationship":
		return true
	default:
		return false
	}
}

// isChildRelationshipField reports whether field names a child relationship of
// the object. Every list in a record that is converted asks, and the answer
// takes a look at every object, so it is kept for the org's own definitions.
func (vm *VM) isChildRelationshipField(definition storage.ObjectDefinition, field string) bool {
	if vm == nil || vm.Org == nil || definition.APIName == "" || strings.TrimSpace(field) == "" {
		return false
	}
	held, ok := vm.Org.Objects[definition.APIName]
	if !ok || !sameMap(held.Definition.Fields, definition.Fields) {
		return vm.scanChildRelationshipField(definition, field)
	}
	vm.ensureMetadataCacheGeneration()
	// The scan reads installed objects only. More can be installed later, and
	// not the same ones in every clone, so no other VM sees these answers.
	key := childRelationshipFieldKey{definition.APIName, field, vm.childNameVersion(), len(vm.Org.Objects)}
	found, ok := vm.childRelationshipFields[key]
	if !ok {
		found = vm.scanChildRelationshipField(definition, field)
		if vm.childRelationshipFields == nil {
			vm.childRelationshipFields = make(map[childRelationshipFieldKey]bool)
		}
		vm.childRelationshipFields[key] = found
	}
	return found
}

func (vm *VM) scanChildRelationshipField(definition storage.ObjectDefinition, field string) bool {
	api := vm.currentSourceAPIVersion()
	earlier := !vm.newRefusals()
	childRelationshipScanVisits.Add(uint64(len(vm.Org.Objects)))
	for childName, childObject := range vm.Org.Objects {
		if storage.IsChangeEventObject(childObject.Definition) {
			continue
		}
		for _, relation := range childObject.Definition.Relations {
			if !storage.PlatformChildRelationshipAvailableAtVersion(definition.APIName, childName, relation.Field, api) {
				continue
			}
			if !relationshipTargetsObject(relation, definition.APIName) {
				continue
			}
			childRelationshipName := relation.ChildRelationship
			if childRelationshipName == "" {
				childRelationshipName = derivedVMChildRelationshipName(childObject.Definition, relation.Field, earlier)
			}
			if vmRelationshipNameMatches(vm.relationshipNamespace(field), childRelationshipName, field) {
				return true
			}
		}
	}
	_, _, found := vm.platformChildRelationship(definition, field)
	return found
}

func (vm *VM) platformChildRelationship(parent storage.ObjectDefinition, name string) (string, storage.Relationship, bool) {
	child, relation, ok := storage.LookupPlatformChildRelationshipAtVersion(parent, name, vm.currentSourceExecutionPolicy().APIVersion)
	if ok && strings.HasSuffix(strings.ToLower(child), "__share") {
		if _, loaded := storage.ResolveObjectName(*vm.Org, child); !loaded {
			return "", storage.Relationship{}, false
		}
	}
	return child, relation, ok
}

// derivedVMChildRelationshipName names the child relationship of a lookup field
// that declares none.
func derivedVMChildRelationshipName(definition storage.ObjectDefinition, field string, earlier bool) string {
	if storage.UnderivedChildRelationship(definition.APIName, field, earlier) {
		return ""
	}
	if strings.TrimSpace(definition.PluralLabel) != "" {
		return normalizeDerivedChildRelationshipName(definition.PluralLabel)
	}
	if strings.TrimSpace(definition.Label) != "" {
		return normalizeDerivedChildRelationshipName(definition.Label)
	}
	if definition.APIName != "" {
		return normalizeDerivedChildRelationshipName(definition.APIName)
	}
	return ""
}

func normalizeDerivedChildRelationshipName(name string) string {
	name = strings.ReplaceAll(strings.TrimSpace(name), " ", "")
	if name == "" {
		return ""
	}
	if strings.HasSuffix(name, "ys") && len(name) > 2 {
		return strings.TrimSuffix(name, "ys") + "ies"
	}
	if strings.HasSuffix(name, "s") {
		return name
	}
	if strings.HasSuffix(name, "y") && len(name) > 1 {
		return strings.TrimSuffix(name, "y") + "ies"
	}
	return name + "s"
}

func sObjectIDFromFields(fields map[string]Value) storage.ID {
	for _, name := range []string{"Id", "id"} {
		if id, ok := sObjectIDFromValue(fields[name]); ok {
			return id
		}
	}
	names := make([]string, 0)
	for name := range fields {
		if strings.EqualFold(name, "Id") && name != "Id" && name != "id" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		if id, ok := sObjectIDFromValue(fields[name]); ok {
			return id
		}
	}
	return ""
}

func sObjectIDFromValue(value Value) (storage.ID, bool) {
	if value.Kind == ValueString {
		if value.Text == "" {
			return "", false
		}
		return storage.ID(value.Text), true
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		if raw, err := platformScalarText(value, "Id"); err == nil && raw != "" {
			return storage.ID(raw), true
		}
	}
	return "", false
}

func vmValueFromRecord(record storage.Record) Value {
	value := Object(record.Object)
	if record.ID != "" {
		value.Fields["Id"] = platformScalar("Id", string(record.ID))
	}
	for field, fieldValue := range record.Fields {
		putVMFieldPath(value, field, vmValueFromStorage(fieldValue))
	}
	for relationship, records := range record.Children {
		children := make([]Value, 0, len(records))
		for _, child := range records {
			children = append(children, vmValueFromRecord(child))
		}
		value.Fields[relationship] = List(children...)
	}
	for field, isNull := range record.ExplicitNulls {
		if isNull {
			value.Fields[field] = Null
		}
	}
	putSystemFields(value, record.System)
	return value
}

func (vm *VM) hydrateParentLookupFields(value Value) {
	vm.hydrateParentLookupFieldsWithStoredValues(value, true)
}

func (vm *VM) hydrateParentLookupFieldsWithStoredValues(value Value, loadStored bool) {
	if vm == nil || vm.Org == nil || value.Kind != ValueObject {
		return
	}
	_, definition, ok := vm.sObjectDefinitionForRead(value.Type)
	if !ok {
		return
	}
	storedFields := map[string]storage.Value(nil)
	if id := sObjectIDFromFields(value.Fields); loadStored && id != "" {
		if record, ok := vm.findOrgRecord(value.Type, id); ok {
			storedFields = record.Fields
		}
	}
	for _, relation := range definition.Relations {
		if strings.TrimSpace(relation.Field) == "" || strings.TrimSpace(relation.ParentRelationship) == "" {
			continue
		}
		if _, exists := value.Fields[relation.Field]; !exists && storedFields != nil {
			if storedValue, ok := storedFields[relation.Field]; ok {
				value.Fields[relation.Field] = vmValueFromStorage(storedValue)
			}
		}
		if _, exists := value.Fields[relation.Field]; exists {
			continue
		}
		relationshipValue, ok := value.Fields[relation.ParentRelationship]
		if !ok || relationshipValue.Kind != ValueObject {
			continue
		}
		loadedAliases := 0
		for _, alias := range vm.parentRelationshipValueAliases(value.Type, relation.ParentRelationship) {
			if _, ok := value.Fields[alias]; ok {
				loadedAliases++
			}
		}
		if loadedAliases > 1 {
			continue
		}
		if _, idValue, ok := objectFieldValue(relationshipValue, "Id"); ok && idValue.Kind != ValueNull {
			value.Fields[relation.Field] = idValue
		}
	}
}

func relationReferencesObject(relation storage.Relationship, objectName string) bool {
	for _, parent := range relation.ParentObjects {
		if strings.EqualFold(parent, objectName) {
			return true
		}
	}
	return false
}

func (vm *VM) vmValueFromRecord(record storage.Record) Value {
	value := Object(record.Object)
	if record.ID != "" {
		id := record.ID
		if storage.IsProjectEventSubscriber(record) {
			id = storage.EventSubscriberVisibleID
			value.Fields[sobjectEventSubscriberStorageIDField] = platformScalar("Id", string(record.ID))
		}
		value.Fields["Id"] = platformScalar("Id", string(id))
	}
	for field, fieldValue := range record.Fields {
		vm.putVMRecordFieldPath(value, record.Object, field, vm.stampedValueFromStorage(fieldValue))
	}
	for relationship, records := range record.Children {
		children := make([]Value, 0, len(records))
		for _, child := range records {
			children = append(children, vm.vmValueFromRecord(child))
		}
		list := List(children...)
		if childType := vm.childRelationshipListType(record.Object, relationship, records); childType != "" {
			list.Type = "List<" + childType + ">"
		}
		markJSONChildQueryResult(&list, map[string]Value{
			"totalSize": Int(int64(len(children))),
			"done":      Bool(true),
		}, true)
		value.Fields[relationship] = list
		if canonical := vm.canonicalChildRelationshipName(record.Object, relationship); canonical != "" && !strings.EqualFold(canonical, relationship) {
			value.Fields[canonical] = list
		}
	}
	for field, isNull := range record.ExplicitNulls {
		if isNull {
			value.Fields[field] = Null
		}
	}
	vm.collapseNullParentRelationshipObjects(&value, record.Object)
	vm.hydrateParentLookupFields(value)
	putSystemFields(value, record.System)
	return value
}

// Select once for a result set. Ordinary projects use the original conversion
// path without a subscriber test for each record or child record.
func (vm *VM) recordConverterForOrg(org *storage.OrgState) func(storage.Record) Value {
	if org != nil {
		if state, ok := org.Objects["EventBusSubscriber"]; ok {
			for _, record := range state.Records {
				if storage.IsProjectEventSubscriber(record) {
					return vm.vmValueFromRecord
				}
			}
		}
	}
	return vm.vmValueFromOrdinaryRecord
}

// Keep this path aligned with vmValueFromRecord; it avoids subscriber-specific
// checks in projects without EventBusSubscriber rows.
func (vm *VM) vmValueFromOrdinaryRecord(record storage.Record) Value {
	value := Object(record.Object)
	if record.ID != "" {
		value.Fields["Id"] = platformScalar("Id", string(record.ID))
	}
	for field, fieldValue := range record.Fields {
		vm.putVMRecordFieldPath(value, record.Object, field, vm.stampedValueFromStorage(fieldValue))
	}
	for relationship, records := range record.Children {
		children := make([]Value, 0, len(records))
		for _, child := range records {
			children = append(children, vm.vmValueFromOrdinaryRecord(child))
		}
		list := List(children...)
		if childType := vm.childRelationshipListType(record.Object, relationship, records); childType != "" {
			list.Type = "List<" + childType + ">"
		}
		markJSONChildQueryResult(&list, map[string]Value{
			"totalSize": Int(int64(len(children))),
			"done":      Bool(true),
		}, true)
		value.Fields[relationship] = list
		if canonical := vm.canonicalChildRelationshipName(record.Object, relationship); canonical != "" && !strings.EqualFold(canonical, relationship) {
			value.Fields[canonical] = list
		}
	}
	for field, isNull := range record.ExplicitNulls {
		if isNull {
			value.Fields[field] = Null
		}
	}
	vm.collapseNullParentRelationshipObjects(&value, record.Object)
	vm.hydrateParentLookupFields(value)
	putSystemFields(value, record.System)
	return value
}

func (vm *VM) collapseNullParentRelationshipObjects(value *Value, objectName string) {
	if vm == nil || vm.Org == nil || value == nil || value.Kind != ValueObject || value.Fields == nil {
		return
	}
	canonicalObject, ok := vm.resolveObjectName(objectName)
	if !ok {
		canonicalObject = objectName
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if !ok {
		return
	}
	for _, relation := range object.Definition.Relations {
		relationshipName := relation.ParentRelationship
		if strings.TrimSpace(relationshipName) == "" {
			continue
		}
		actual, relationship, ok := objectFieldValue(*value, relationshipName)
		if !ok || relationship.Kind != ValueObject {
			continue
		}
		parentType := ""
		for _, parent := range relation.ParentObjects {
			if resolved, ok := vm.resolveObjectName(parent); ok {
				parentType = resolved
				break
			}
			if strings.TrimSpace(parent) != "" {
				parentType = parent
				break
			}
		}
		if parentType != "" {
			vm.collapseNullParentRelationshipObjects(&relationship, parentType)
		}
		if parentRelationshipObjectIsMissing(relationship) {
			typedNull := Null
			if parentType != "" {
				typedNull.Type = parentType
				typedNull.Runtime = relationshipNullRuntime
			}
			value.Fields[actual] = typedNull
			continue
		}
		value.Fields[actual] = relationship
	}
	for field, fieldValue := range value.Fields {
		if isInternalSObjectField(field) || !customRelationshipLikeSOQLNameForVM(field) || fieldValue.Kind != ValueObject {
			continue
		}
		parentType := fieldValue.Type
		if parentType == "" || !vm.isSObjectLikeType(parentType) {
			if inferred, ok := vm.parentRelationshipObjectType(canonicalObject, field); ok {
				parentType = inferred
			}
		}
		if parentType != "" {
			vm.collapseNullParentRelationshipObjects(&fieldValue, parentType)
		}
		if parentRelationshipObjectIsMissing(fieldValue) {
			typedNull := Null
			if parentType != "" {
				typedNull.Type = parentType
				typedNull.Runtime = relationshipNullRuntime
			}
			value.Fields[field] = typedNull
			continue
		}
		value.Fields[field] = fieldValue
	}
}

func customRelationshipLikeSOQLNameForVM(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	return strings.HasSuffix(lower, "__r") && strings.Count(lower, "__") >= 1
}

func parentRelationshipObjectIsMissing(value Value) bool {
	if value.Kind != ValueObject || value.Fields == nil {
		return false
	}
	if _, id, ok := objectFieldValue(value, "Id"); ok && id.Kind != ValueNull {
		return false
	}
	seenField := false
	for field, fieldValue := range value.Fields {
		if isInternalSObjectField(field) {
			continue
		}
		seenField = true
		if isExplicitSObjectField(value, field) {
			return false
		}
		if fieldValue.Kind != ValueNull {
			return false
		}
	}
	return seenField
}

func parentRelationshipObjectIsMissingDeep(value Value) bool {
	if value.Kind != ValueObject || value.Fields == nil {
		return false
	}
	if _, id, ok := objectFieldValue(value, "Id"); ok && id.Kind != ValueNull {
		return false
	}
	seenField := false
	for field, fieldValue := range value.Fields {
		if isInternalSObjectField(field) {
			continue
		}
		seenField = true
		if isExplicitSObjectField(value, field) {
			return false
		}
		if fieldValue.Kind == ValueObject && parentRelationshipObjectIsMissingDeep(fieldValue) {
			continue
		}
		if fieldValue.Kind != ValueNull {
			return false
		}
	}
	return seenField
}

func (vm *VM) canonicalChildRelationshipName(parentObject, relationship string) string {
	return vm.childRelationshipLookup(parentObject, relationship).CanonicalRelationship
}

func (vm *VM) childRelationshipListType(parentObject, relationship string, records []storage.Record) string {
	if lookup := vm.childRelationshipLookup(parentObject, relationship); lookup.ChildType != "" {
		return lookup.ChildType
	}
	if vm == nil || vm.Org == nil || strings.TrimSpace(parentObject) == "" || strings.TrimSpace(relationship) == "" {
		for _, record := range records {
			if strings.TrimSpace(record.Object) != "" {
				return record.Object
			}
		}
		return ""
	}
	for _, record := range records {
		if strings.TrimSpace(record.Object) != "" {
			return record.Object
		}
	}
	return ""
}

func (vm *VM) childRelationshipLookup(parentObject, relationship string) childRelationshipLookup {
	vm.ensureMetadataCacheGeneration()
	if vm == nil || vm.Org == nil {
		return childRelationshipLookup{}
	}
	parentObject = strings.TrimSpace(parentObject)
	relationship = strings.TrimSpace(relationship)
	if parentObject == "" || relationship == "" {
		return childRelationshipLookup{}
	}
	canonicalParent, ok := vm.resolveObjectName(parentObject)
	if !ok {
		canonicalParent = parentObject
	}
	if vm.childRelationshipLookupCache == nil {
		vm.childRelationshipLookupCache = newChildRelationshipLookupCache()
	}
	api := vm.currentSourceAPIVersion()
	earlier := !vm.newRefusals()
	key := childRelationshipLookupKey{ParentObject: canonicalParent, Relationship: relationship, APIVersion: vm.childNameVersion()}
	if cached, ok := vm.childRelationshipLookupCache.load(key); ok {
		return cached
	}
	lookup := childRelationshipLookup{}
	matches := make([]string, 0, 1)
	for childName, childState := range vm.childRelationshipScanCandidates(canonicalParent) {
		childRelationshipScanVisits.Add(1)
		if storage.IsChangeEventObject(childState.Definition) {
			continue
		}
		for _, relation := range childState.Definition.Relations {
			if !storage.PlatformChildRelationshipAvailableAtVersion(canonicalParent, childName, relation.Field, api) {
				continue
			}
			if !relationshipTargetsObject(relation, canonicalParent) {
				continue
			}
			childRelationshipName := relation.ChildRelationship
			if childRelationshipName == "" {
				childRelationshipName = derivedVMChildRelationshipName(childState.Definition, relation.Field, earlier)
			}
			if childRelationshipName != "" && vmRelationshipNameMatches(vm.relationshipNamespace(relationship), childRelationshipName, relationship) {
				matches = appendUniqueStringFold(matches, childName)
				if lookup.CanonicalRelationship == "" {
					switch {
					case hasSuffixFold(childRelationshipName, "__r") || hasSuffixFold(relationship, "__r"):
						lookup.CanonicalRelationship = childRelationshipName
					case strings.HasSuffix(relation.Field, "__c"):
						lookup.CanonicalRelationship = relationship + "__r"
					default:
						lookup.CanonicalRelationship = relationship
					}
				}
			}
		}
	}
	if childName := vm.bestChildRelationshipObject(matches); childName != "" {
		lookup.ChildType = childName
	}
	if lookup.ChildType == "" {
		parent, loaded := vm.Org.Objects[canonicalParent]
		if !loaded {
			parent.Definition.APIName = canonicalParent
		}
		if child, relation, ok := vm.platformChildRelationship(parent.Definition, relationship); ok {
			lookup.ChildType = child
			lookup.CanonicalRelationship = relation.ChildRelationship
		}
	}
	return vm.childRelationshipLookupCache.store(key, lookup)
}

func isSObjectSystemField(field string) bool {
	var buf asciiLowerBuffer
	switch string(buf.lower(field)) {
	case "id", "createddate", "createdbyid", "lastmodifieddate", "lastmodifiedbyid", "systemmodstamp", "ownerid", "isdeleted":
		return true
	default:
		return false
	}
}

func isSObjectSystemUserReferenceField(field string) bool {
	switch {
	case strings.EqualFold(field, "CreatedById"),
		strings.EqualFold(field, "LastModifiedById"),
		strings.EqualFold(field, "OwnerId"):
		return true
	default:
		return false
	}
}

func putSystemFields(value Value, fields storage.SystemFields) {
	if fields.CreatedDate != "" {
		value.Fields["CreatedDate"] = platformScalar("Datetime", fields.CreatedDate)
		unmarkExplicitSObjectField(&value, "CreatedDate")
	}
	if fields.CreatedByID != "" {
		value.Fields["CreatedById"] = platformScalar("Id", string(fields.CreatedByID))
		unmarkExplicitSObjectField(&value, "CreatedById")
	}
	if fields.LastModifiedDate != "" {
		value.Fields["LastModifiedDate"] = platformScalar("Datetime", fields.LastModifiedDate)
		unmarkExplicitSObjectField(&value, "LastModifiedDate")
	}
	if fields.LastModifiedByID != "" {
		value.Fields["LastModifiedById"] = platformScalar("Id", string(fields.LastModifiedByID))
		unmarkExplicitSObjectField(&value, "LastModifiedById")
	}
	if fields.SystemModstamp != "" {
		value.Fields["SystemModstamp"] = platformScalar("Datetime", fields.SystemModstamp)
		unmarkExplicitSObjectField(&value, "SystemModstamp")
	}
	if fields.OwnerID != "" {
		// Refreshing bookkeeping must retain an owner explicitly supplied by the caller.
		value.Fields["OwnerId"] = platformScalar("Id", string(fields.OwnerID))
	}
	value.Fields["IsDeleted"] = Bool(fields.IsDeleted)
	unmarkExplicitSObjectField(&value, "IsDeleted")
}

func putVMFieldPath(root Value, field string, fieldValue Value) {
	if !strings.Contains(field, ".") {
		root.Fields[field] = fieldValue
		return
	}
	parts := strings.Split(field, ".")
	current := root
	for _, part := range parts[:len(parts)-1] {
		next, ok := current.Fields[part]
		if !ok || next.Kind != ValueObject {
			next = Object(part)
			current.Fields[part] = next
		}
		current = next
	}
	current.Fields[parts[len(parts)-1]] = fieldValue
}

func (vm *VM) putVMRecordFieldPath(root Value, objectName, field string, fieldValue Value) {
	// Unaliased toLabel projects onto its source field in the Apex record view.
	// Explicit aliases are already plain keys in the projected storage record.
	if open := strings.IndexByte(field, '('); open > 0 && strings.EqualFold(strings.TrimSpace(field[:open]), "TOLABEL") {
		if fields := selectedSOQLFunctionFields(field); len(fields) == 1 {
			field = fields[0]
		}
	}
	// A current-object qualifier is not a parent relationship. Use the same
	// schema-aware identity check as the queried-field visibility markers.
	if dot := strings.IndexByte(field, '.'); dot >= 0 && vm.soqlFieldQualifierMatchesObject(objectName, field[:dot]) {
		field = strings.TrimSpace(field[dot+1:])
	}
	if !strings.Contains(field, ".") {
		if fieldValue.Kind == ValueNull {
			if parentType, ok := vm.parentRelationshipObjectType(objectName, field); ok {
				fieldValue.Type = parentType
				fieldValue.Runtime = relationshipNullRuntime
			}
		}
		root.Fields[field] = fieldValue
		return
	}
	parts := strings.Split(field, ".")
	current := root
	currentObject := objectName
	for _, part := range parts[:len(parts)-1] {
		// Populated relationship keys use schema spelling, regardless of which
		// projected field reaches this parent first during record-map iteration.
		if relation, known := vm.parentRelationshipMetadata(currentObject, part); known && relation.ParentRelationship != "" {
			part = relation.ParentRelationship
		}
		next, ok := current.Fields[part]
		if !ok {
			// SELECT paths may spell the same relationship with different casing.
			// Reuse its object so projected fields share one queried-field view.
			for name, value := range current.Fields {
				if strings.EqualFold(name, part) {
					part, next, ok = name, value, true
					break
				}
			}
		}
		if !ok || next.Kind != ValueObject {
			nextType := part
			if parentType, ok := vm.parentRelationshipObjectType(currentObject, part); ok {
				nextType = parentType
			}
			next = Object(nextType)
			current.Fields[part] = next
		}
		current = next
		if parentType, ok := vm.parentRelationshipObjectType(currentObject, part); ok {
			currentObject = parentType
		} else if next.Type != "" {
			currentObject = next.Type
		}
	}
	leaf := parts[len(parts)-1]
	if fieldValue.Kind == ValueNull {
		if parentType, ok := vm.parentRelationshipObjectType(currentObject, leaf); ok {
			fieldValue.Type = parentType
			fieldValue.Runtime = relationshipNullRuntime
		}
	}
	current.Fields[leaf] = fieldValue
}

func (vm *VM) parentRelationshipObjectType(objectName, relationshipName string) (string, bool) {
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" || strings.TrimSpace(relationshipName) == "" {
		return "", false
	}
	if strings.EqualFold(relationshipName, "UserRecordAccess") && storage.SupportsUserRecordAccessRelationship(objectName) {
		return "UserRecordAccess", true
	}
	canonicalObject, ok := vm.resolveObjectName(objectName)
	if !ok {
		canonicalObject = objectName
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if !ok {
		return "", false
	}
	for _, relation := range object.Definition.Relations[vm.firstParentRelation(&object.Definition, relationshipName):] {
		if !vmRelationshipNameMatches(vm.relationshipNamespace(relationshipName), relation.ParentRelationship, relationshipName) &&
			!vmParentRelationshipNameMatches(vm.relationshipNamespace(relationshipName), relation.Field, relationshipName) {
			continue
		}
		for _, parent := range relation.ParentObjects {
			if canonicalParent, ok := vm.resolveObjectName(parent); ok {
				return canonicalParent, true
			}
			if strings.TrimSpace(parent) != "" {
				return parent, true
			}
		}
	}
	if relation, ok := vm.syntheticParentRelationship(object.Definition, relationshipName); ok {
		for _, parent := range relation.ParentObjects {
			if canonicalParent, ok := vm.resolveObjectName(parent); ok {
				return canonicalParent, true
			}
			if strings.TrimSpace(parent) != "" {
				return parent, true
			}
		}
	}
	return "", false
}

// relationshipNamespace is the namespace in which name is compared with a
// relationship. A project without one matches bare names, but the prefix of a
// declared package never names the project's own relationship.
func (vm *VM) relationshipNamespace(name string) string {
	if vm.Org.Namespace == "" && len(vm.Org.Metadata.DeclaredPackages) > 0 && vm.Org.DeclaredPackagePrefix(name) != "" {
		return "\x00" // no name is in it
	}
	return vm.Org.Namespace
}

func vmRelationshipNameMatches(namespace, canonical, candidate string) bool {
	if vmRelationshipNameMatchesBase(canonical, candidate) {
		return true
	}
	// A name of another package matches no declared one in a project with a
	// namespace. A project without one keeps the 0.5.4 match of bare names.
	if namespace == "" && vmRelationshipNameMatchesBase(stripAnyNamespaceToken(canonical), stripAnyNamespaceToken(candidate)) ||
		stripAnyNamespaceToken(candidate) == candidate && vmRelationshipNameMatchesBase(stripAnyNamespaceToken(canonical), candidate) {
		return true
	}
	if namespace == "" {
		return false
	}
	strippedCanonical := storage.StripNamespaceToken(namespace, canonical)
	strippedCandidate := storage.StripNamespaceToken(namespace, candidate)
	return vmRelationshipNameMatchesBase(strippedCanonical, candidate) ||
		vmRelationshipNameMatchesBase(canonical, strippedCandidate) ||
		vmRelationshipNameMatchesBase(strippedCanonical, strippedCandidate)
}

func vmRelationshipNameMatchesBase(canonical, candidate string) bool {
	if canonical == candidate || strings.EqualFold(canonical, candidate) {
		return true
	}
	if hasSuffixFold(candidate, "__r") && strings.EqualFold(canonical+"__r", candidate) {
		return true
	}
	if hasSuffixFold(canonical, "__r") && strings.EqualFold(canonical[:len(canonical)-3], candidate) {
		return true
	}
	return false
}

func storageValueFromVM(value Value) (storage.Value, error) {
	return storageValueFromVMWithin(value, nil)
}

// storageValueFromVMWithin converts a value that sits in the lists of within. A list that
// contains itself has no stored form.
func storageValueFromVMWithin(value Value, within []*Coll) (storage.Value, error) {
	switch value.Kind {
	case ValueNull:
		return storage.NullValue(), nil
	case ValueString:
		return storage.StringValue(value.Text), nil
	case ValueInt:
		return storage.IntegerValue(value.Int), nil
	case ValueDecimal:
		return storage.DecimalValue(decimalStorageText(value)), nil
	case ValueBool:
		return storage.BooleanValue(value.Bool), nil
	case ValueList:
		if slices.Contains(within, value.Coll) {
			return storage.Value{}, fmt.Errorf("unsupported storage value: a list that contains itself")
		}
		within = append(within, value.Coll)
		values := make([]storage.Value, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			converted, err := storageValueFromVMWithin(item, within)
			if err != nil {
				return storage.Value{}, err
			}
			values = append(values, converted)
		}
		return storage.ListValue(values...), nil
	case ValueObject:
		if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
			switch strings.ToLower(value.Type) {
			case "id", "string":
				return storage.StringValue(raw.Text), nil
			case "date":
				return storage.DateValueWithTime(raw.Text, value.Fields[dateSecondOfDayField].Int), nil
			case "datetime":
				return storage.DateTimeValue(raw.Text), nil
			case "time":
				return storage.StringValue(raw.Text), nil
			case "blob":
				return storage.BlobValue(raw.Text), nil
			}
		}
		return storage.Value{}, fmt.Errorf("unsupported storage value %s", value.Kind)
	default:
		return storage.Value{}, fmt.Errorf("unsupported storage value %s", value.Kind)
	}
}

func storageValueFromVMForField(value Value, field storage.Field) (storage.Value, error) {
	fieldType := field.Type
	if value.Kind == ValueNull || fieldType == storage.FieldAny {
		return storageValueFromVM(value)
	}
	switch fieldType {
	case storage.FieldCalculated, storage.FieldSummary:
		return storageValueFromVM(value)
	case storage.FieldID, storage.FieldReference:
		if fieldReferencesNamedMetadata(field) {
			if value.Kind == ValueString {
				return storage.StringValue(value.Text), nil
			}
			if text, ok := platformScalarObjectText(value); ok {
				return storage.StringValue(text), nil
			}
		}
		if value.Kind == ValueString {
			return storage.IDValue(storage.ID(value.Text)), nil
		}
		if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
			if raw, err := platformScalarText(value, "Id"); err == nil {
				return storage.IDValue(storage.ID(raw)), nil
			}
		}
	case storage.FieldString, storage.FieldPicklist, storage.FieldMultiPicklist:
		if value.Kind == ValueString && strings.EqualFold(value.Type, "Id") {
			if len(value.Text) == 15 {
				return storage.StringValue(textFieldIDStorageText(value.Text, field)), nil
			}
			return storage.StringValue(value.Text), nil
		}
		if value.Kind == ValueString {
			if (fieldType == storage.FieldPicklist || fieldType == storage.FieldMultiPicklist) && value.Text == "" {
				return storage.NullValue(), nil
			}
			return storageValueFromVM(value)
		}
		if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
			if raw, err := platformScalarText(value, "Id"); err == nil {
				if len(raw) == 15 {
					raw = textFieldIDStorageText(raw, field)
				}
				return storage.StringValue(raw), nil
			}
		}
	case storage.FieldBlob:
		if value.Kind == ValueObject && value.Type == "Blob" {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return storage.BlobValue(raw.Text), nil
			}
		}
		if value.Kind == ValueString {
			return storage.BlobValue(value.Text), nil
		}
	case storage.FieldTime:
		// Time uses the existing clock string storage representation. Its field
		// metadata restores the Apex scalar on assignment and subsequent reads.
		if value.Kind == ValueString {
			return storage.StringValue(value.Text), nil
		}
		if value.Kind == ValueObject && value.Type == "Time" {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return storage.StringValue(raw.Text), nil
			}
		}
	case storage.FieldDate:
		if value.Kind == ValueString {
			return storage.DateValue(value.Text), nil
		}
		if value.Kind == ValueObject && value.Type == "Date" {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				if field.APIName == "LastTransferDate" {
					return storage.DateValueWithTime(raw.Text, value.Fields[dateSecondOfDayField].Int), nil
				}
				return storage.DateValue(raw.Text), nil
			}
		}
	case storage.FieldDateTime:
		if value.Kind == ValueString {
			return storage.DateTimeValue(value.Text), nil
		}
		if value.Kind == ValueObject && value.Type == "Date" {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return storage.DateTimeValue(raw.Text + "T00:00:00Z"), nil
			}
		}
		if value.Kind == ValueObject && value.Type == "Datetime" {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return storage.DateTimeValue(raw.Text), nil
			}
		}
	case storage.FieldBoolean:
		if value.Kind == ValueBool {
			return storageValueFromVM(value)
		}
	case storage.FieldInteger:
		if value.Kind == ValueInt {
			return storageValueFromVM(value)
		}
		if untypedIntegralDecimalLiteral(value) {
			return storage.IntegerValue(int64(value.Decimal)), nil
		}
	case storage.FieldDecimal:
		if value.Kind == ValueInt {
			text := strconv.FormatInt(value.Int, 10)
			displayType := strings.TrimSpace(field.DisplayType)
			// F003/N001/N006: assigning an Integer to a metadata-backed Number
			// retains scale zero. Decimal/Double inputs keep their own scale;
			// materialized reads apply the declared field scale separately.
			preserveScale := strings.EqualFold(displayType, "CURRENCY") ||
				strings.EqualFold(displayType, "PERCENT") ||
				(field.ScaleSpecified && strings.EqualFold(displayType, "DOUBLE"))
			if !preserveScale {
				text += ".0"
			}
			return storage.DecimalValue(text), nil
		}
		if value.Kind == ValueDecimal {
			// N002/N007: a Double becomes Decimal using its public representation,
			// including integral .0 and the scale of scientific notation. Its
			// backing text alone loses that scale when the Double tag is dropped.
			if numberFieldKeepsDoubleText(field) && isFloatBackedDecimal(value) {
				if converted, err := decimalFromText(doubleDisplayText(value.Decimal)); err == nil {
					value = converted
				}
			}
			return storageValueFromVM(value)
		}
	}
	return storage.Value{}, fmt.Errorf("cannot assign %s to %s field", value.Kind, fieldType)
}

func fieldReferencesNamedMetadata(field storage.Field) bool {
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, "EntityDefinition") || strings.EqualFold(target, "FieldDefinition") {
			return true
		}
	}
	return false
}

func textFieldIDStorageText(raw string, field storage.Field) string {
	if len(raw) == 15 && (field.Length <= 0 || field.Length >= 18) {
		return apexIDTo18(raw)
	}
	return raw
}

func vmValueFromStorage(value storage.Value) Value {
	switch value.Kind {
	case storage.ValueNull:
		return Null
	case storage.ValueString:
		return String(value.String)
	case storage.ValueDate:
		date := platformScalar("Date", value.String)
		if value.Integer != 0 {
			date.Fields[dateSecondOfDayField] = Int(value.Integer)
		}
		return date
	case storage.ValueDateTime:
		return platformScalar("Datetime", value.String)
	case storage.ValueBlob:
		return platformScalar("Blob", value.String)
	case storage.ValueInteger:
		return Int(value.Integer)
	case storage.ValueBoolean:
		return Bool(value.Boolean)
	case storage.ValueDecimal:
		out, err := decimalFromText(value.Decimal)
		if err != nil {
			return String(value.Decimal)
		}
		return out
	case storage.ValueID:
		return platformScalar("Id", string(value.ID))
	case storage.ValueList:
		values := make([]Value, 0, len(value.List))
		for _, item := range value.List {
			values = append(values, vmValueFromStorage(item))
		}
		return List(values...)
	default:
		return Null
	}
}

func coerceSObjectFieldRuntimeValue(value Value, field storage.Field) Value {
	if value.Kind == ValueNull {
		return value
	}
	// Unsaved picklist and multi-select values retain an explicit empty String
	// (org capture sobject_empty_string_fields). DML still normalizes it through
	// storageValueFromVMForField when persisting it.
	if (field.Type == storage.FieldPicklist || field.Type == storage.FieldMultiPicklist) && value.Kind == ValueString && value.Text == "" {
		return value
	}
	stored, err := storageValueFromVMForField(value, field)
	if err != nil {
		return value
	}
	converted := vmValueFromStorage(stored)
	// An unchanged literal assigned to an unsaved field still aliases
	// the source text. Storage reads and conversions have no such origin.
	if value.optionalChecked == &literalMarker && converted.Kind == ValueString && converted.Text == value.Text && !heapIDHandle(converted) {
		converted = sourceLiteral(converted)
	}
	if value.datetimeWeekTerm != 0 && converted.Kind == ValueObject && converted.Type == "Datetime" {
		converted.datetimeWeekTerm = value.datetimeWeekTerm
	}
	if field.Type == storage.FieldTime && converted.Kind == ValueString {
		return platformScalar("Time", converted.Text)
	}
	return converted
}

// numberFieldKeepsDoubleText reports whether assigning a Double to the field
// stores the Double's public text (5.0, 1.0E-7) as a Decimal. Native Number,
// Currency and Percent fields all do.
func numberFieldKeepsDoubleText(field storage.Field) bool {
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "DOUBLE":
		return field.ScaleSpecified
	case "CURRENCY", "PERCENT":
		return true
	}
	return false
}

func coerceStoredSObjectFieldRuntimeValue(value Value, field storage.Field) Value {
	if value.Kind == ValueNull {
		return storageFieldNullValue(field)
	}
	// Formula fields retain CALCULATED storage identity and expose their
	// declared return type through DisplayType, including Time.
	timeField := field.Type == storage.FieldTime ||
		(field.Type == storage.FieldCalculated && strings.EqualFold(field.DisplayType, "TIME"))
	if timeField && value.Kind == ValueString {
		return platformScalar("Time", value.Text)
	}
	if value.Kind != ValueString || !sObjectFieldReadsAsNumeric(field) {
		return value
	}
	text := strings.TrimSpace(value.Text)
	if text == "" {
		out, _ := decimalFromText("0")
		return out
	}
	out, err := decimalFromText(text)
	if err != nil {
		return value
	}
	return out
}

func coerceReadSObjectFieldRuntimeValue(receiver, value Value, field storage.Field) Value {
	if value.soqlEmptyCurrencyDisplay {
		// FORMAT exposes display text even in the original numeric field slot.
		return String(value.Text)
	}
	if rawRecordTypeDefaultRuntimeValue(value, field) {
		return storageFieldNullValue(field)
	}
	if !receiver.classInstance && !receiver.projectClass && field.Type == storage.FieldAddress && value.Kind == ValueMap {
		// Compound JSON payloads retain their stored map representation. A
		// schema Address read exposes the platform value and its accessors.
		address := newSystemAddress()
		for encoded, component := range value.Coll.GetMap() {
			key, ok := value.Coll.GetMapKeys()[encoded]
			if !ok || key.Kind != ValueString {
				return value
			}
			switch component.Kind {
			case ValueNull, ValueString, ValueInt, ValueDecimal:
			default:
				return value
			}
			address.Fields[key.Text] = component
		}
		return address
	}
	// R254: persisted unmanaged metadata can retain an empty namespace String
	// from an older source load. Its Apex field value is raw null.
	if hasSuffixFold(receiver.Type, "__mdt") && strings.EqualFold(field.APIName, "NamespacePrefix") &&
		value.Kind == ValueString && value.Text == "" {
		return typedNull("String")
	}
	// MetadataRelationship fields targeting EntityDefinition or FieldDefinition
	// expose their qualified API name as Apex String values. Relationship
	// hydration may temporarily carry that name with Id identity; normalize it
	// before ordinary reference coercion can apply 15-character Id semantics.
	if fieldReferencesNamedMetadata(field) {
		if text, ok := platformScalarObjectText(value); ok {
			return String(text)
		}
		if value.Kind == ValueString {
			value.Type = ""
			value.Static = ""
			value.Runtime = ""
			return value
		}
	}
	value = coerceStoredSObjectFieldRuntimeValue(value, field)
	// Caller-owned inputs keep their assigned precision. Trigger and query views
	// have a minimum declared Currency or explicit Number scale without rounding
	// overprecision.
	_, queried := receiver.Fields[sobjectQueriedFieldsField]
	materialized := savedSObjectView(receiver)
	scaleZeroNumber := field.ScaleSpecified && strings.EqualFold(strings.TrimSpace(field.DisplayType), "DOUBLE")
	scaleZeroCurrency := field.Precision > 0 && (strings.EqualFold(strings.TrimSpace(field.DisplayType), "CURRENCY") ||
		strings.EqualFold(strings.TrimSpace(field.DisplayType), "PERCENT"))
	if queried && !isTriggerSObject(receiver) && !dmlAccessibleSObject(receiver) && field.Type == storage.FieldDecimal &&
		field.Scale == 0 && (scaleZeroNumber || scaleZeroCurrency) &&
		value.Kind == ValueDecimal && !strings.ContainsAny(value.Text, "eE") {
		// A queried scale-zero Number drops
		// fractional trailing zeroes without rounding nonzero overprecision.
		// Scale-zero Currency has the same queried view.
		// Constructor and trigger views retain the assigned Decimal scale.
		value.Text = normalizeComputedDecimalText(value.Text)
	}
	declaredScale := strings.EqualFold(strings.TrimSpace(field.DisplayType), "CURRENCY") ||
		strings.EqualFold(strings.TrimSpace(field.DisplayType), "PERCENT") ||
		(field.ScaleSpecified && strings.EqualFold(strings.TrimSpace(field.DisplayType), "DOUBLE"))
	if !materialized || field.Type != storage.FieldDecimal || !declaredScale ||
		value.Kind != ValueDecimal || field.Scale <= decimalScale(value) {
		return value
	}
	rational, ok := valueDecimalRat(value)
	if !ok {
		return value
	}
	padded, err := decimalFromText(rational.FloatString(field.Scale))
	if err != nil {
		return value
	}
	return padded
}

// savedSObjectView reports whether a record comes from a trigger or a query, not
// from the code that made it.
func savedSObjectView(receiver Value) bool {
	_, queried := receiver.Fields[sobjectQueriedFieldsField]
	return isTriggerSObject(receiver) || queried && !dmlAccessibleSObject(receiver)
}

// savedPlaces gives a Number or Currency of a trigger or query record the decimal
// places that Apex sees there. read is the field as read, stored its value in the
// record.
//   - A field with two places shows 10.000 as 10.00, and a total of it 12.00, not
//     12.
//   - A value that a before trigger assigned stays as written until the save.
//
// Only these two views of Apex are captured. Everything else, such as REST, Bulk,
// aggregates, formulas and reports, reads the stored value. So do Percent fields.
//
// NATIVE total_places/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0. Code saved
// before API 50 keeps the answers it had.
func (vm *VM) savedPlaces(receiver, stored, read Value, field storage.Field) Value {
	if read.Kind != ValueDecimal || strings.ContainsAny(read.Text, "eE") {
		return read
	}
	scale := field.Scale
	switch field.Type {
	case storage.FieldDecimal:
		if scale <= 0 || !field.ScaleSpecified || !capturedPlaces(field) {
			return read
		}
		if stored.Text != read.Text {
			// The read added zeros.
			if stored.Kind == ValueDecimal && isTriggerSObject(receiver) && isExplicitSObjectField(receiver, field.APIName) && vm.newRefusals() {
				return stored
			}
			return read
		}
		if decimalScale(read) <= scale {
			return read
		}
	case storage.FieldSummary:
		amount, ok := dml.SummarizedAmount(vm.Org, field)
		if !ok || !amount.ScaleSpecified || !capturedPlaces(amount) || amount.Scale <= 0 || decimalScale(read) == amount.Scale {
			return read
		}
		scale = amount.Scale
	default:
		return read
	}
	if !savedSObjectView(receiver) || !vm.newRefusals() {
		return read
	}
	number, ok := valueDecimalRat(read)
	if !ok {
		return read
	}
	text := number.FloatString(scale)
	if short, ok := new(big.Rat).SetString(text); !ok || short.Cmp(number) != 0 {
		return read // Digits that count stay.
	}
	if out, err := decimalFromText(text); err == nil {
		return out
	}
	return read
}

func capturedPlaces(field storage.Field) bool {
	kind := strings.TrimSpace(field.DisplayType)
	return strings.EqualFold(kind, "DOUBLE") || strings.EqualFold(kind, "CURRENCY")
}

func coerceRawRecordTypeDefaultTokenRuntimeValue(fieldName string, value Value) Value {
	if value.Kind != ValueString {
		return value
	}
	base := strings.ToLower(storage.StripAnyNamespaceToken(fieldName))
	if !strings.Contains(base, "recordtype") {
		return value
	}
	text := strings.TrimSpace(value.Text)
	if strings.EqualFold(text, "$RecordType.Name") || strings.EqualFold(text, "$RecordType.DeveloperName") {
		return typedNull("String")
	}
	return value
}

func rawRecordTypeDefaultStorageValue(value storage.Value, field storage.Field) bool {
	if value.Kind != storage.ValueString {
		return false
	}
	raw := strings.TrimSpace(field.DefaultValue)
	switch {
	case strings.EqualFold(raw, "$RecordType.Name"), strings.EqualFold(raw, "$RecordType.DeveloperName"):
		return strings.EqualFold(strings.TrimSpace(value.String), raw)
	default:
		return false
	}
}

func rawRecordTypeDefaultRuntimeValue(value Value, field storage.Field) bool {
	if value.Kind != ValueString {
		return false
	}
	raw := strings.TrimSpace(field.DefaultValue)
	switch {
	case strings.EqualFold(raw, "$RecordType.Name"), strings.EqualFold(raw, "$RecordType.DeveloperName"):
		return strings.EqualFold(strings.TrimSpace(value.Text), raw)
	default:
		return false
	}
}

func sObjectFieldReadsAsNumeric(field storage.Field) bool {
	switch field.Type {
	case storage.FieldDecimal, storage.FieldSummary:
		return true
	case storage.FieldCalculated:
		switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
		case "DOUBLE", "CURRENCY", "PERCENT", "INTEGER":
			return true
		}
	}
	return false
}

func decimalStorageText(value Value) string {
	if value.Kind == ValueDecimal && value.Text != "" {
		return value.Text
	}
	return strconv.FormatFloat(value.Decimal, 'f', -1, 64)
}

func soqlQuotedStringLiteral(text string) string {
	text = strings.ReplaceAll(text, `\`, `\u005C`)
	text = strings.ReplaceAll(text, "'", "''")
	return "'" + text + "'"
}

func soqlLiteral(value Value) string {
	value = value.currentMapKeySet()
	switch value.Kind {
	case ValueNull:
		return "null"
	case ValueString:
		if strings.EqualFold(value.Type, "Id") {
			// A typed Id bind is normally emitted bare so the SOQL parser keeps
			// its ID semantics. An all-numeric Salesforce Id is ambiguous with a
			// decimal/integer literal, though; quote that shape so a 15-character
			// Id such as 001000000000001 is not parsed as an Integer.
			if value.Text != "" && strings.Trim(value.Text, "0123456789") == "" {
				return "'" + strings.ReplaceAll(value.Text, "'", "''") + "'"
			}
			// Keep typed Id binds as Id literals so the SOQL engine preserves
			// the case-sensitive 15-character portion. Quoting this value
			// turns it into ordinary text and can make distinct key prefixes
			// compare equal.
			return value.Text
		}
		return soqlQuotedStringLiteral(value.Text)
	case ValueInt:
		return fmt.Sprintf("%d", value.Int)
	case ValueDecimal:
		return decimalStorageText(value)
	case ValueBool:
		if value.Bool {
			return "true"
		}
		return "false"
	case ValueList:
		items := make([]string, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			items = append(items, soqlLiteral(item))
		}
		return "(" + strings.Join(items, ", ") + ")"
	case ValueSet:
		items := make([]string, 0, len(value.Coll.GetSet()))
		for _, item := range value.Coll.GetSet() {
			items = append(items, soqlLiteral(item))
		}
		return "(" + strings.Join(items, ", ") + ")"
	case ValueObject:
		if strings.EqualFold(value.Type, "Date") || strings.EqualFold(value.Type, "Datetime") || strings.EqualFold(value.Type, "Time") {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return raw.Text
			}
		}
		if strings.EqualFold(value.Type, "Id") {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return soqlLiteral(Value{Kind: ValueString, Type: "Id", Text: raw.Text})
			}
		}
		if strings.EqualFold(value.Type, "String") {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return soqlQuotedStringLiteral(raw.Text)
			}
		}
		if idValue, ok := value.Fields["Id"]; ok {
			if idValue.Kind == ValueNull {
				return "null"
			}
			if idValue.Kind == ValueString {
				return "'" + strings.ReplaceAll(idValue.Text, "'", "''") + "'"
			}
			if idValue.Kind == ValueObject && strings.EqualFold(idValue.Type, "Id") {
				if raw, err := platformScalarText(idValue, "Id"); err == nil && raw != "" {
					return "'" + strings.ReplaceAll(raw, "'", "''") + "'"
				}
			}
		}
		return "'" + strings.ReplaceAll(value.String(), "'", "''") + "'"
	default:
		return "'" + strings.ReplaceAll(value.String(), "'", "''") + "'"
	}
}

func (vm *VM) oldRecords(op string, records []storage.Record) ([]storage.Record, error) {
	if op != "update" && op != "delete" && op != "upsert" {
		return nil, nil
	}
	out := make([]storage.Record, 0, len(records))
	for _, record := range records {
		objectName := record.Object
		if canonical, ok := vm.resolveObjectName(record.Object); ok {
			objectName = canonical
		}
		if record.ID == "" {
			out = append(out, storage.Record{Object: objectName})
			continue
		}
		object, ok := vm.Org.Objects[objectName]
		if !ok {
			return nil, fmt.Errorf("dml: unknown object %s", record.Object)
		}
		_, old, ok := storage.LookupRecordByID(object.Records, record.ID)
		if !ok {
			out = append(out, storage.Record{ID: record.ID, Object: objectName})
			continue
		}
		old = old.Clone()
		dml.ShowHeldSummaries(vm.Org, objectName, &old)
		out = append(out, old)
	}
	return out, nil
}

func cloneRuntimeOrgState(org storage.OrgState) storage.OrgState {
	out := org
	if org.Objects != nil {
		out.Objects = make(map[string]storage.ObjectState, len(org.Objects))
		for name, object := range org.Objects {
			copied := object
			if object.Records != nil {
				copied.SetRecords(make(map[storage.ID]storage.Record, len(object.Records)))
				for id, record := range object.Records {
					copied.PutRecord(id, cloneRuntimeSnapshotRecord(record))
				}
			}
			// Runtime DML maintains uniqueness through dml.Engine caches and does
			// not mutate OrgState query indexes. Share them in rollback snapshots
			// rather than cloning large read-only maps for every DML statement.
			copied.Indexes = object.Indexes
			out.Objects[name] = copied
		}
	}
	if org.IDSequences != nil {
		out.IDSequences = make(map[string]uint64, len(org.IDSequences))
		for object, sequence := range org.IDSequences {
			out.IDSequences[object] = sequence
		}
	}
	if org.Transactions != nil {
		out.Transactions = make([]storage.TransactionFrame, len(org.Transactions))
		for i, transaction := range org.Transactions {
			out.Transactions[i] = transaction.Clone()
		}
	}
	return out
}

func snapshotRuntimeOrgState(org *storage.OrgState) storage.OrgState {
	return storage.SnapshotRuntimeOrg(org)
}

func cloneRuntimeSnapshotRecord(record storage.Record) storage.Record {
	out := record
	if record.Fields != nil {
		out.Fields = make(map[string]storage.Value, len(record.Fields))
		for name, value := range record.Fields {
			if value.List == nil {
				out.Fields[name] = value
				continue
			}
			out.Fields[name] = value.Clone()
		}
	}
	if len(record.ExplicitNulls) != 0 {
		out.ExplicitNulls = make(map[string]bool, len(record.ExplicitNulls))
		for name, value := range record.ExplicitNulls {
			out.ExplicitNulls[name] = value
		}
	} else {
		out.ExplicitNulls = nil
	}
	// Child relationship query projections are not mutated by storage DML and
	// are expensive to deep-clone in large rollback snapshots.
	out.Children = nil
	return out
}

func cloneObjectDefinition(definition storage.ObjectDefinition) storage.ObjectDefinition {
	out := definition
	if definition.Fields != nil {
		out.Fields = make(map[string]storage.Field, len(definition.Fields))
		for name, field := range definition.Fields {
			copied := field
			copied.SummaryFilterItems = append([]storage.SummaryFilterItem(nil), field.SummaryFilterItems...)
			copied.FilteredLookupInfo = cloneFilteredLookupInfo(field.FilteredLookupInfo)
			copied.ReferenceTo = append([]string(nil), field.ReferenceTo...)
			copied.PicklistValues = append([]storage.PicklistValue(nil), field.PicklistValues...)
			out.Fields[name] = copied
		}
	}
	out.Relations = append([]storage.Relationship(nil), definition.Relations...)
	out.RecordTypes = append([]storage.RecordTypeInfo(nil), definition.RecordTypes...)
	out.ValidationRules = append([]storage.ValidationRule(nil), definition.ValidationRules...)
	out.WorkflowRules = append([]storage.WorkflowRule(nil), definition.WorkflowRules...)
	out.FlowRules = append([]storage.FlowRule(nil), definition.FlowRules...)
	out.Indexes = append([]storage.IndexDefinition(nil), definition.Indexes...)
	if definition.Metadata != nil {
		out.Metadata = make(map[string]string, len(definition.Metadata))
		for key, value := range definition.Metadata {
			out.Metadata[key] = value
		}
	}
	return out
}

// Before triggers need the full User, but an unchanged locale copied from SOQL
// or the before-image is not part of the caller's update.
func (vm *VM) markInheritedUserLocale(record *storage.Record, input, before storage.Record, caller *Value) {
	const field = "LocaleSidKey"
	if !strings.EqualFold(record.Object, "User") || record.DMLTriggerAssigned(field) || input.HasExplicitNull(field) {
		return
	}
	if _, supplied := input.GetField(field); supplied &&
		(caller == nil || !vm.queriedSObjectFieldsIncludes(*caller, field) || isUserSetSObjectFieldAlias(*caller, field)) {
		return
	}
	current, present := record.GetField(field)
	old, existed := before.GetField(field)
	if present && existed && storage.ValuesEqual(current, old) {
		record.MarkDMLLocaleInherited()
	}
}

// Remove fields copied only to provide a complete before-trigger view. Preserve
// caller input and trigger changes for the DML engine to validate normally.
func removeUnchangedHydratedDMLFields(records, original, before []storage.Record) {
	for i := range records {
		if i >= len(original) || i >= len(before) {
			records[i].ClearDMLTriggerAssignments()
			continue
		}
		switch records[i].Object {
		case "PermissionSetAssignment":
			const field = "IsActive"
			if _, supplied := original[i].GetField(field); supplied || original[i].HasExplicitNull(field) || records[i].DMLTriggerAssigned(field) {
				break
			}
			active, present := records[i].GetField(field)
			old, existed := before[i].GetField(field)
			if present && existed && storage.ValuesEqual(active, old) {
				deleteRecordFieldAliases(&records[i], field)
			}
		case "FeedItem", "FeedComment":
			// A stored null editor was copied into the before-trigger view.
			// It must not be validated as a caller write during a body edit.
			const field = "LastEditById"
			if _, supplied := original[i].GetField(field); !supplied &&
				!original[i].HasExplicitNull(field) && before[i].HasExplicitNull(field) {
				for key := range records[i].ExplicitNulls {
					if strings.EqualFold(key, field) {
						delete(records[i].ExplicitNulls, key)
					}
				}
			}
		}
		if !strings.EqualFold(records[i].Object, "Account") {
			records[i].ClearDMLTriggerAssignments()
			continue
		}
		person, ok := before[i].GetField("IsPersonAccount")
		if !ok || person.Kind != storage.ValueBoolean || !person.Boolean {
			records[i].ClearDMLTriggerAssignments()
			continue
		}
		for _, field := range []string{"Name", "RecordTypeId"} {
			if records[i].DMLTriggerAssigned(field) && !strings.EqualFold(field, "Name") {
				continue
			}
			if _, supplied := original[i].GetField(field); supplied || original[i].HasExplicitNull(field) {
				continue
			}
			value, present := records[i].GetField(field)
			old, existed := before[i].GetField(field)
			if !present || !existed || (!records[i].DMLTriggerAssigned(field) && !storageValuesEqualForVM(storage.Field{CaseSensitive: true}, value, old)) {
				continue
			}
			for key := range records[i].Fields {
				if strings.EqualFold(key, field) {
					delete(records[i].Fields, key)
				}
			}
		}
		records[i].ClearDMLTriggerAssignments()
	}
}

func preserveUpdateExplicitNulls(records, original []storage.Record) {
	for i := range records {
		if i >= len(original) || len(original[i].ExplicitNulls) == 0 {
			continue
		}
		if records[i].ExplicitNulls == nil {
			records[i].ExplicitNulls = make(map[string]bool)
		}
		for field, isNull := range original[i].ExplicitNulls {
			if !isNull {
				continue
			}
			if _, ok := records[i].GetField(field); ok || records[i].HasExplicitNull(field) {
				continue
			}
			records[i].ExplicitNulls[field] = true
		}
	}
}

func deleteCaseInsensitiveVMStorageField(fields map[string]storage.Value, field string) {
	if fields == nil || field == "" {
		return
	}
	for existing := range fields {
		if existing != field && strings.EqualFold(existing, field) {
			delete(fields, existing)
		}
	}
}

func deleteVMStorageFieldAlias(definition storage.ObjectDefinition, namespace string, fields map[string]storage.Value, field string) {
	if fields == nil || field == "" {
		return
	}
	for existing := range fields {
		if existing == field {
			continue
		}
		if vmStorageFieldAliasMatches(definition, namespace, existing, field) {
			delete(fields, existing)
		}
	}
}

func deleteVMStorageNullAlias(definition storage.ObjectDefinition, namespace string, fields map[string]bool, field string) {
	if fields == nil || field == "" {
		return
	}
	for existing := range fields {
		if existing == field {
			continue
		}
		if vmStorageFieldAliasMatches(definition, namespace, existing, field) {
			delete(fields, existing)
		}
	}
}

func vmStorageFieldAliasMatches(definition storage.ObjectDefinition, namespace, existing, field string) bool {
	if strings.EqualFold(existing, field) {
		return true
	}
	if definition.APIName == "" {
		return false
	}
	canonicalField, ok := storage.ResolveFieldName(definition, namespace, field)
	if !ok {
		return false
	}
	canonicalExisting, ok := storage.ResolveFieldName(definition, namespace, existing)
	return ok && strings.EqualFold(canonicalExisting, canonicalField)
}

func (vm *VM) classifyUpsert(record storage.Record, externalIDField string) (string, storage.Record, error) {
	objectName := record.Object
	if canonical, ok := vm.resolveObjectName(record.Object); ok {
		objectName = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return "", storage.Record{}, fmt.Errorf("dml: unknown object %s", record.Object)
	}
	if record.ID != "" {
		_, old, ok := storage.LookupRecordByID(object.Records, record.ID)
		if ok && !old.System.IsDeleted {
			return "update", old.Clone(), nil
		}
		return "update", storage.Record{ID: record.ID, Object: objectName}, nil
	}
	fieldName, value, ok := upsertMatchField(object.Definition, vm.Org.Namespace, record, externalIDField)
	if !ok {
		return "insert", storage.Record{Object: objectName}, nil
	}
	if key := dml.NewUpsertKey(fieldName, object.Definition.Fields[fieldName], value); !key.Blank() {
		for _, id := range key.Matches(object, 1) {
			stored := object.Records[id]
			return "update", stored.Clone(), nil
		}
	}
	return "insert", storage.Record{Object: objectName}, nil
}

// setStoredKey gives a row that is matched by its external key the key as it is stored,
// before any trigger. The caller's own object keeps what it has.
// NATIVE upsert_key_more/org.tsv seen*
func (vm *VM) setStoredKey(record *storage.Record, old storage.Record, externalIDField string) {
	if record.ID != "" {
		return
	}
	definition := vm.Org.Objects[old.Object].Definition
	field, value, ok := upsertMatchField(definition, vm.Org.Namespace, *record, externalIDField)
	if !ok || strings.EqualFold(field, "Id") {
		return
	}
	var updated *storage.Record
	if old.ID != "" {
		updated = &old
	}
	dml.NewUpsertKey(field, definition.Fields[field], value).SetOn(record, updated)
}

func upsertMatchField(definition storage.ObjectDefinition, namespace string, record storage.Record, externalIDField string) (string, storage.Value, bool) {
	if externalIDField != "" {
		fieldName := externalIDField
		if canonical, ok := storage.ResolveFieldName(definition, namespace, fieldName); ok {
			fieldName = canonical
		}
		value, ok := record.GetField(fieldName)
		return fieldName, value, ok && value.Kind != storage.ValueNull
	}
	return "", storage.Value{}, false
}

func storageValuesEqualForVM(field storage.Field, left, right storage.Value) bool {
	if left.Kind == storage.ValueString && right.Kind == storage.ValueString && !field.CaseSensitive {
		return strings.EqualFold(left.String, right.String)
	}
	if left.Kind != right.Kind {
		if left.Kind == storage.ValueID && right.Kind == storage.ValueString {
			return string(left.ID) == right.String
		}
		if left.Kind == storage.ValueString && right.Kind == storage.ValueID {
			return left.String == string(right.ID)
		}
		return false
	}
	switch left.Kind {
	case storage.ValueNull:
		return true
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime:
		return left.String == right.String
	case storage.ValueDecimal:
		if left.Decimal == right.Decimal {
			return true
		}
		leftNumber, leftOK := new(big.Rat).SetString(left.Decimal)
		rightNumber, rightOK := new(big.Rat).SetString(right.Decimal)
		return leftOK && rightOK && leftNumber.Cmp(rightNumber) == 0
	case storage.ValueInteger:
		return left.Integer == right.Integer
	case storage.ValueBoolean:
		return left.Boolean == right.Boolean
	case storage.ValueID:
		return left.ID == right.ID
	default:
		return false
	}
}

func stringSliceContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func storageIDFromValue(value storage.Value) storage.ID {
	switch value.Kind {
	case storage.ValueID:
		return value.ID
	case storage.ValueString:
		return storage.ID(value.String)
	default:
		return ""
	}
}

func (vm *VM) afterRecords(op string, records []storage.Record, results []dml.Result) ([]storage.Record, error) {
	if op == "delete" {
		return records, nil
	}
	out := make([]storage.Record, 0, len(records))
	for i, record := range records {
		if i >= len(results) || !results[i].Success {
			continue
		}
		id := results[i].ID
		if id == "" {
			id = record.ID
		}
		objectName := record.Object
		if canonical, ok := vm.resolveObjectName(record.Object); ok {
			objectName = canonical
		}
		object := vm.Org.Objects[objectName]
		_, stored, ok := storage.LookupRecordByID(object.Records, id)
		if !ok {
			continue
		}
		stored = stored.Clone()
		dml.ShowHeldSummaries(vm.Org, objectName, &stored)
		out = append(out, stored)
	}
	return out, nil
}

// triggerMatchCache is shared across clones produced by CloneRuntime so that
// repeated DML in test methods does not rebuild the same trigger lookup
// table for every test. Reads dominate; an RWMutex keeps the hot path cheap
// without locking out concurrent --parallel-methods workers.
type triggerMatchCache struct {
	mu      sync.RWMutex
	entries map[string][]Trigger
}

func (c *triggerMatchCache) load(key string) ([]Trigger, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.entries[key]
	return value, ok
}

func (c *triggerMatchCache) store(key string, value []Trigger) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.entries[key] = value
	c.mu.Unlock()
}

func (c *triggerMatchCache) reset() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.entries = make(map[string][]Trigger)
	c.mu.Unlock()
}

func recordsShareSingleObject(records []storage.Record) bool {
	if len(records) <= 1 {
		return true
	}
	first := strings.TrimSpace(records[0].Object)
	for i := 1; i < len(records); i++ {
		if !strings.EqualFold(first, strings.TrimSpace(records[i].Object)) {
			return false
		}
	}
	return true
}

// A mixed list can exceed the trigger batch size as a whole while each
// object's trigger list still fits. Platform events have their own limits.
func hasOversizedTriggerGroup(records []storage.Record, batchSize int) bool {
	counts := make(map[string]int)
	for _, record := range records {
		if hasSuffixFold(record.Object, "__e") {
			continue
		}
		counts[record.Object]++
		if counts[record.Object] > batchSize {
			return true
		}
	}
	return false
}

// A trigger sees its batch by Id. Keep the caller's positions for edits and addError.
// NATIVE dml_row_order/org.tsv custom, stdAccount, many, refuse_before, refuse_after.
func triggerRowOrder(records []storage.Record) []int {
	for i := 1; i < len(records); i++ {
		if storage.IDIdentityKey(records[i-1].ID) > storage.IDIdentityKey(records[i].ID) {
			order := make([]int, len(records))
			for j := range order {
				order[j] = j
			}
			sortRowsByID(records, order)
			return order
		}
	}
	return nil
}

func sortRowsByID(records []storage.Record, indices []int) {
	slices.SortStableFunc(indices, func(a, b int) int {
		return cmp.Compare(storage.IDIdentityKey(records[a].ID), storage.IDIdentityKey(records[b].ID))
	})
}

func groupedRecordIndicesByObject(records []storage.Record, groupLimit int) [][]int {
	order := make([]string, 0)
	byObject := make(map[string][]int)
	for i, record := range records {
		objectName := record.Object
		key := strings.ToLower(objectName)
		if _, ok := byObject[key]; !ok {
			order = append(order, key)
		}
		byObject[key] = append(byObject[key], i)
	}
	groups := make([][]int, 0, len(order))
	for _, key := range order {
		indices := byObject[key]
		if groupLimit > 0 && !hasSuffixFold(key, "__e") {
			for len(indices) > groupLimit {
				groups = append(groups, indices[:groupLimit])
				indices = indices[groupLimit:]
			}
		}
		groups = append(groups, indices)
	}
	return groups
}

// Captured Account permission failures consume a statement and all submitted
// rows, even when the write itself is rejected before reaching the engine.
func (vm *VM) chargeAccountPermissionDML(rows int) error {
	if err := vm.chargeDMLStatement(rows); err != nil {
		return err
	}
	return vm.incrementLimit("cpuTime", rows)
}

// chargeDMLPermissionDenial charges a permission denial that returns before
// the row pipeline. A partial insert with refused setup rows already charged
// its submitted list.
func (vm *VM) chargeDMLPermissionDenial(rows int, options dml.Options) error {
	if options.ApexSetupInsertRowsRefused {
		return nil
	}
	return vm.chargeAccountPermissionDML(rows)
}

// saveAllowedRows runs a partial call without its denied rows and returns the
// results in input order.
func (vm *VM) saveAllowedRows(op string, input Value, failures []*dml.Result, denied int, externalIDField string, options dml.Options, result *Result, dmlMode string) (Value, error) {
	if err := validateDMLListEntries(input); err != nil {
		return Null, err
	}
	var allowed []Value
	for i, record := range dmlAccessRecords(input) {
		if failures[i] == nil {
			allowed = append(allowed, record)
		}
	}
	var saved []dml.Result
	if len(allowed) == 0 {
		if err := vm.chargeDMLPermissionDenial(denied, options); err != nil {
			return Null, err
		}
	} else {
		// The allowed rows charge the statement.
		if !options.ApexSetupInsertRowsRefused {
			if err := vm.incrementLimit("dmlRows", denied); err != nil {
				return Null, err
			}
		}
		var err error
		saved, err = vm.applyDMLWithRecordAccess(op, List(allowed...), false, externalIDField, options, result, dmlMode, "", 0)
		if err != nil {
			return Null, err
		}
	}
	merged := make([]dml.Result, len(failures))
	next := 0
	for i, failure := range failures {
		if failure != nil {
			merged[i] = *failure
		} else {
			merged[i] = saved[next]
			next++
		}
	}
	return fieldKeyDMLResultsValue(op, input, merged), nil
}

func (vm *VM) chargeDMLStatement(rows int) error {
	if err := vm.incrementLimit("dmlStatements", 1); err != nil {
		return err
	}
	return vm.incrementLimit("dmlRows", rows)
}

// allAccountRecords reports a non-empty record set of Account SObjects only.
func allAccountRecords(vm *VM, records []Value) bool {
	for _, record := range records {
		if record.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(record), "Account") {
			return false
		}
	}
	return len(records) > 0
}

// defaultRunAsReadSharingUpdate preserves the row-level failures in the
// named test captures for Case (APIs 50–68) and Lead (APIs 67–68).
func (vm *VM) defaultRunAsReadSharingUpdate(op string, value Value) bool {
	entry := vm.testExecutionEntry
	if op != "update" || value.Kind != ValueObject || entry == nil || !strings.EqualFold(vm.currentClass, entry.className) || len(vm.callStack) != entry.depth {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	if !ok || !class.IsTest || methodHasModifier(class.Modifiers, "with sharing") ||
		methodHasModifier(class.Modifiers, "without sharing") || methodHasModifier(class.Modifiers, "inherited sharing") {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if !vm.explicitRunAsDMLContext() || vm.currentUserProfileName(vm.testContext.CurrentUser) != "Standard User" {
		return false
	}
	objectName := vm.canonicalSObjectValueType(value)
	if vm.runAsReadCaseUpdate(op, objectName) {
		return true
	}
	if (api != "67.0" && api != "68.0") || objectName != "Lead" ||
		!vm.capturedReadSharingUpdate(op, value, objectName, "Company", false) {
		return false
	}
	record, err := vm.recordFromValue(&value)
	if err != nil {
		return false
	}
	stored, found := vm.findOrgRecord(record.Object, record.ID)
	if !found || !storage.IDsEqual(stored.System.OwnerID, stored.System.CreatedByID) {
		return false
	}
	_, owner, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, stored.System.OwnerID)
	profile, _ := owner.GetField("ProfileId")
	return found && vm.currentProfileName(storageValueIDText(profile)) == "System Administrator"
}

// defaultAnonymousReadLeadUpdate is the separately authenticated Standard User
// observations in lead_read_anonymous_update/org.tsv (APIs 50.0–68.0).
func (vm *VM) defaultAnonymousReadLeadUpdate(op string, value Value) bool {
	if op != "update" || value.Kind != ValueObject || vm.testContext != nil || vm.currentTrigger || vm.Org == nil || vm.currentUserProfileName(vm.executionUser) != "Standard User" {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(api) {
		return false
	}
	permissionSetFound := false
	for _, source := range vm.assignedPermissionSources(vm.currentUserID()) {
		match := true
		for _, field := range []string{"PermissionsApiEnabled", "PermissionsAuthorApex", "PermissionsViewSetup", "PermissionsModifyMetadata", "PermissionsViewRoles"} {
			if !vm.sourceUserPermission(source, field) {
				match = false
				break
			}
		}
		if match {
			permissionSetFound = true
			break
		}
	}
	selected, queried := value.Fields[sobjectQueriedFieldsField]
	if !permissionSetFound || !queried || selected.Kind != ValueMap || len(selected.Coll.GetMap()) != 3 ||
		selected.Coll.GetMap()[mapKey(String("company"))].Kind != ValueBool || !vm.capturedReadSharingUpdate(op, value, "Lead", "Company", true) {
		return false
	}
	for _, name := range explicitSObjectFieldNamesInInsertionOrder(value) {
		if !strings.EqualFold(name, "Id") && !strings.EqualFold(name, "Company") {
			return false
		}
	}
	record, err := vm.recordFromValue(&value)
	if err != nil {
		return false
	}
	stored, found := vm.findOrgRecord(record.Object, record.ID)
	if !found || !storage.IDsEqual(stored.System.OwnerID, stored.System.CreatedByID) {
		return false
	}
	_, owner, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, stored.System.OwnerID)
	profile, _ := owner.GetField("ProfileId")
	return found && vm.currentProfileName(storageValueIDText(profile)) == "System Administrator"
}

func (vm *VM) capturedReadSharingUpdate(op string, value Value, objectName, changedField string, queried bool) bool {
	if op != "update" || value.Kind != ValueObject || vm.Org == nil || vm.currentTrigger ||
		!strings.EqualFold(vm.Org.Objects[objectName].Definition.SharingModel, "Read") {
		return false
	}
	record, err := vm.recordFromValue(&value)
	if err != nil || !strings.EqualFold(record.Object, objectName) || record.ID == "" {
		return false
	}
	stored, found := vm.findOrgRecord(record.Object, record.ID)
	if !found || !strings.HasPrefix(string(stored.System.OwnerID), "005") ||
		vm.currentUserCanWriteRecord(record.Object, stored, vm.currentUserID(), op) {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	fieldChanged := false
	for name, fieldValue := range value.Fields {
		if isInternalSObjectField(name) || strings.EqualFold(name, "Id") {
			continue
		}
		if (queried || dmlAccessibleSObject(value)) && isSObjectSystemField(name) && !isExplicitSObjectField(value, name) && !isUserSetSObjectField(value, name) {
			continue
		}
		if isDefaultedSObjectField(value, name) && !isExplicitSObjectField(value, name) && !isUserSetSObjectField(value, name) {
			continue
		}
		field, exists := definition.Fields[vm.resolveSObjectFieldName(objectName, name)]
		if !exists || field.Type != storage.FieldString || fieldValue.Kind != ValueString {
			return false
		}
		old, present := stored.GetField(name)
		if !present || old.Kind != storage.ValueString || old.String != fieldValue.Text {
			if !strings.EqualFold(name, changedField) {
				return false
			}
			fieldChanged = true
		}
	}
	return fieldChanged
}

func (vm *VM) executeDML(op string, expr ir.Expr, externalIDField string, mode ir.DMLMode, result *Result) error {
	defer vm.suspendHeapAccount()()
	defer vm.enterHeapDML()()
	vm.loadHeapDMLMode(mode)
	if mode == ir.DMLModeSystem {
		if err := vm.validateExplicitAccessLevel(accessLevelValue("SYSTEM_MODE")); err != nil {
			return err
		}
	}
	traceStart, traceStartedAt := traceSpanStart(result)
	if op == "merge" {
		if expr.Kind != ir.ExprCall || len(expr.Args) < 2 {
			return fmt.Errorf("merge statement requires master and duplicate record(s)")
		}
		args := make([]Value, 0, len(expr.Args))
		for _, arg := range expr.Args {
			value, err := vm.eval(arg, result)
			if err != nil {
				return err
			}
			args = append(args, value)
		}
		value, err := vm.executeDatabaseMergeWithMode(args, mode, result)
		appendDurationTraceLazy(result, "apex.dml."+op, "apex.dml", traceStart, traceDurationSince(traceStartedAt), func() map[string]any {
			return vm.traceDMLArgs(op, nil, len(args))
		})
		if err != nil {
			return err
		}
		results := []Value{value}
		if value.Kind == ValueList {
			results = value.Coll.GetList()
		}
		for _, mergeResult := range results {
			if mergeResult.Kind != ValueObject {
				continue
			}
			success, ok := mergeResult.Fields["success"]
			if ok && success.Kind == ValueBool && success.Bool {
				continue
			}
			if errValue, ok := mergeResult.Fields["error"]; ok && errValue.Kind == ValueString && errValue.Text != "" {
				return errors.New(errValue.Text)
			}
			return errors.New("merge failed")
		}
		return nil
	}
	value, err := vm.eval(expr, result)
	if err != nil {
		return err
	}
	if op == "delete" {
		if err := vm.validateDeleteStatementIDs(value); err != nil {
			return err
		}
	}
	if err := validateDMLListEntries(value); err != nil {
		return err
	}
	if op == "delete" {
		if err := vm.requireDeleteIDs(value, vm.resolveDMLMode(mode)); err != nil {
			return err
		}
	}
	if _, _, err := vm.businessHoursDMLRefusal(op, value, true, false, vm.resolveDMLMode(mode)); err != nil {
		return err
	}
	if _, err := vm.setupObjectDMLRefusal(op, value, true, false, vm.resolveDMLMode(mode)); err != nil {
		if op == "insert" && mode == ir.DMLModeUser && apexversion.Before(vm.currentMethod.APIVersion, 58) {
			return legacyUserModeSecurityException(err, "System.SecurityException")
		}
		return err
	}
	if _, _, err := vm.knowledgeDMLRefusal(op, value, true, false, vm.resolveDMLMode(mode)); err != nil {
		return err
	}
	if op == "upsert" {
		externalIDField = vm.upsertStatementSelectorField(value, externalIDField)
	}
	if op == "insert" && (value.Kind == ValueObject || value.Kind == ValueList) {
		// Before API 67 the Loyalty Promotion statement reaches required-field
		// validation even when describe denies create. Newer saved tests fail
		// the statement at the object permission boundary first.
		if apexversion.AtLeast(vm.currentMethod.APIVersion, 67) && vm.loyaltyOutboundSavedTest() {
			for _, record := range dmlAccessRecords(value) {
				if vm.loyaltyPromotionCreateDenied(vm.canonicalSObjectValueType(record)) {
					return newExceptionError("System.TypeException", "DML operation INSERT not allowed on Promotion")
				}
			}
		}
		if err := vm.standardEventStatementInsertBoundary(value); err != nil {
			return err
		}
		// Statement insert rejects scalar
		// events and concrete event lists, including erased or empty lists.
		// A list constructed as List<SObject> keeps its ordinary DML path
		// (W019); Database.insert has a separate static-type contract (W005).
		eventType := runtimeObjectType(value)
		if value.Kind == ValueList {
			eventType, _ = collectionElementType(eventType)
		}
		// The send-email quick action's own objects are not internal types
		// either. A scalar cannot be caught; a typed list can.
		// NATIVE null_order_setup/org.tsv L4Oer oeone, oerone, oerTyped2 istest 50.0-68.0.
		if dml.OutgoingEmailObject(eventType) {
			const message = "Argument must be of internal sObject type. use insertAsync() or insertImmediate() instead"
			if value.Kind != ValueList {
				return &RuntimeError{
					Type: "System.UnexpectedException", Message: message, Stack: vm.stackFrames(),
					PlatformFault: true, reportPlatformFaultType: true,
				}
			}
			return newExceptionError("System.DmlException", message)
		}
		if vm.hasPlatformEventMetadata(eventType) {
			return newExceptionError("System.DmlException", "Argument must be of internal sObject type. use insertAsync() or insertImmediate() instead")
		}
	}
	var traceRecords []storage.Record
	if traceIsEnabled(result) {
		var recordsErr error
		traceRecords, _, recordsErr = vm.recordsFromValueForTrace(value)
		if recordsErr != nil {
			return recordsErr
		}
	} else if vm.Org == nil {
		if _, _, recordsErr := vm.recordsFromValue(value); recordsErr != nil {
			return recordsErr
		}
	}
	dmlMode := vm.resolveDMLMode(mode)
	if mode == ir.DMLModeDefault {
		if err := vm.defaultRunAsDMLDenial(op, value); err != nil {
			return err
		}
		// In a test run, code saved at 67 or 68 rejects loaded defaults
		// whatever data mode it resolves to (codeKeyedInsertDefaults).
		if op == "insert" {
			if err := vm.codeKeyedInsertDefaultDenial(value, dmlMode, insertStatementDefaults); err != nil {
				return err
			}
		}
		// A scalar upsert of a new loaded record is rejected as its insert
		// (lookup_loaded_cells LcxLoadedCellsTest upsertLoaded and
		// lookup_child_insert_routes LcxCrossObjectTest upsert*, 67.0-68.0).
		if op == "upsert" && externalIDField == "" && value.Kind == ValueObject && stringField(value, "Id") == "" {
			if err := vm.entryKeyedInsertDefaultDenial(value, upsertStatementDefaults); err != nil {
				return err
			}
		}
	}
	if dmlMode == "USER_MODE" {
		// A selector-free Account upsert with person accounts enabled keeps the
		// Account branch below, which charges the statement and its rows
		// before the field-access DmlException (native person_account_followups
		// review/permissions.tsv and review2/permissions.tsv readonly rows,
		// APIs 62.0 and 67.0: |1|1 scalar, |1|2 list).
		if mode == ir.DMLModeUser && (externalIDField == "" || strings.EqualFold(externalIDField, "Id")) &&
			!(op == "upsert" && vm.accountPersonAccountsEnabled() && allAccountRecords(vm, dmlAccessRecords(value))) {
			if err := vm.explicitRunAsObjectDMLDenial(op, value, value.Kind == ValueObject); err != nil {
				return err
			}
		}
		if err := vm.userModeUpsertKeyFieldDenial(op, value, externalIDField, ""); err != nil {
			return err
		}
		permissionOp := op
		if mode == ir.DMLModeDefault && op == "upsert" && externalIDField == "" && value.Kind == ValueObject && strings.EqualFold(vm.canonicalSObjectValueType(value), "Account") {
			// person_account_profile_routes captures new scalar Account upserts
			// with read/create but no edit grant. Keep the permission choice
			// scoped to that default-mode, selector-free insert branch.
			_, id, hasID := objectFieldValue(value, "Id")
			if !hasID || id.Kind == ValueNull {
				permissionOp = "insert"
			}
		}
		// The enabled-feature capture also covers a singleton Account list
		// whose upsert takes the create branch under the read/create profile.
		if mode == ir.DMLModeDefault && op == "upsert" && externalIDField == "" && value.Kind == ValueList && len(value.Coll.GetList()) == 1 && vm.runAsSecureDefaults() && vm.accountPersonAccountsEnabled() && vm.currentUserObjectPermission("Account", "isAccessible") && vm.currentUserObjectPermission("Account", "isCreateable") && !vm.currentUserObjectPermission("Account", "isUpdateable") {
			record := value.Coll.GetList()[0]
			if record.Kind == ValueObject && strings.EqualFold(vm.canonicalSObjectValueType(record), "Account") {
				_, id, hasID := objectFieldValue(record, "Id")
				if !hasID || id.Kind == ValueNull {
					permissionOp = "insert"
				}
			}
		}
		if mode == ir.DMLModeUser && op == "upsert" && (externalIDField == "" || strings.EqualFold(externalIDField, "Id")) && vm.accountPersonAccountsEnabled() {
			// The captured selector-free Account routes check create for new
			// records and update for records with an Id, including lists.
			records := dmlAccessRecords(value)
			accounts := len(records) > 0 && vm.currentUserObjectPermission("Account", "isAccessible")
			for _, record := range records {
				if record.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(record), "Account") {
					accounts = false
					break
				}
			}
			if accounts {
				for _, record := range records {
					_, id, hasID := objectFieldValue(record, "Id")
					rowOp := "insert"
					if hasID && id.Kind != ValueNull {
						rowOp = "update"
						if vm.currentUserObjectPermission("Account", "isAccessible") && vm.currentUserObjectPermission("Account", "isCreateable") && !vm.currentUserObjectPermission("Account", "isUpdateable") {
							if err := vm.chargeAccountPermissionDML(len(records)); err != nil {
								return err
							}
							return readonlyObjectDMLException(rowOp, "Account", vm.currentSourceExecutionPolicy().APIVersion)
						}
					} else if vm.currentUserObjectPermission("Account", "isAccessible") && !vm.currentUserObjectPermission("Account", "isCreateable") {
						if err := vm.chargeAccountPermissionDML(len(records)); err != nil {
							return err
						}
						return newExceptionError("DmlException", "Operation failed due to fields being inaccessible on Sobject Account, check errors on Exception or Result! ")
					}
					if err := vm.enforceUserModeDMLAccess(rowOp, record, Value{}); err != nil {
						return err
					}
				}
				permissionOp = ""
			}
		}
		savedStatement, savedCheck := vm.explicitUserModeStatement, vm.dmlStatementCheck
		vm.explicitUserModeStatement, vm.dmlStatementCheck = mode == ir.DMLModeUser, true
		err := vm.enforceUserModeDMLAccess(permissionOp, value, Value{}, externalIDField)
		vm.explicitUserModeStatement, vm.dmlStatementCheck = savedStatement, savedCheck
		if err != nil {
			return err
		}
		// At source APIs 67 and 68 a default-mode update rejects the
		// document lookup when the SOQL query selected it.
		if op == "update" && mode == ir.DMLModeDefault && value.Kind == ValueObject &&
			(apexversion.Range{Since: 67, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) &&
			strings.EqualFold(vm.canonicalSObjectValueType(value), "ContentVersion") &&
			containsString(value.Fields[sobjectQueriedFieldsField].Coll.GetMapOrder(), mapKey(String("contentdocumentid"))) {
			return newExceptionError("DmlException", "Operation failed due to fields being inaccessible on Sobject ContentVersion, check errors on Exception or Result! ")
		}
		if op == "insert" && mode == ir.DMLModeDefault && value.Kind == ValueList {
			if err := vm.enforceContactListInsertFieldAccess(value); err != nil {
				return err
			}
		}
		if op == "insert" && mode == ir.DMLModeDefault && value.Kind == ValueObject && strings.EqualFold(value.Type, "CartDeliveryGroup") {
			if err := vm.checkCartDeliveryGroupInsertFields(value); err != nil {
				return err
			}
		}
		if op == "insert" && mode == ir.DMLModeDefault {
			if err := vm.defaultInsertFieldError(value); err != nil {
				return err
			}
		}
		if op == "insert" && mode == ir.DMLModeDefault && vm.loadedReadOnlyDefaultInsertChecked() {
			if err := vm.enforceReadOnlyConstructorDefaults(value); err != nil {
				return err
			}
		}
		if op == "insert" && mode == ir.DMLModeDefault && vm.savedGroupOwnerDefaultScope() {
			if err := vm.enforceLoadedGroupOwnerDefault(value); err != nil {
				return err
			}
		}
	}
	traceStart, traceStartedAt = traceSpanStart(result)
	var results []dml.Result
	value = value.asOfNow() // The results follow the rows of the statement.
	dmlOptions := dml.Options{
		AllowTestHistoryInsert: op == "insert" && vm.allowTestHistoryInsert(),
		ExplicitUserMode:       mode == ir.DMLModeUser,
		UpdateSharingReadOnly:  mode == ir.DMLModeDefault && op == "update" && value.Kind == ValueList && len(value.Coll.GetList()) == 1,
	}
	dmlOptions.ApexRejectNullPersonRecordType = op == "insert" || op == "upsert"
	if op == "insert" && value.Kind == ValueList && mode == ir.DMLModeDefault {
		dmlOptions.SavedLetterheadAPI = vm.isolatedLetterheadInsertAPI(value)
		dmlOptions.SavedLetterheadListStatement = true
		dmlOptions.SavedLoadedInsertAPI, dmlOptions.SavedLoadedInsertCleared, dmlOptions.SavedLoadedInsertDeepCloned = vm.isolatedLoadedInsertAPI(value)
	}
	if op == "insert" && value.Kind == ValueList && mode != ir.DMLModeUser {
		dmlOptions.SavedQueueInsertAPI = vm.isolatedSavedQueueAPI()
		dmlOptions.SavedInsertAPI = vm.isolatedSavedInsertAPI()
		dmlOptions.SavedTerritoryAPI = vm.isolatedSavedTerritoryAPI()
	}
	if op == "insert" && mode == ir.DMLModeDefault {
		dmlOptions.SavedReferenceAPI = vm.savedReferenceInsertAPI(nil, true)
		if value.Kind == ValueList {
			vm.outboundTemplateStockInsertReferences(&dmlOptions)
		}
	}
	if op == "insert" {
		dmlOptions.ApexRecordTypeInsertMode = vm.recordTypeDMLMode(dmlMode)
		dmlOptions.ApexCheckPersonRecordTypeGrant = vm.checksPersonRecordTypeGrant()
	}
	if op == "update" {
		dmlOptions.ApexRecordTypeUpdateMode = vm.recordTypeDMLMode(dmlMode)
	}
	dmlOptions.ApexScratchUngrantedRecordTypes = (op == "insert" || op == "update") && vm.scratchUngrantedRecordTypesApply()
	dmlOptions.ApexScratchUngrantedRecordTypeChecks = (op == "insert" || op == "update") && vm.scratchUngrantedRecordTypeChecksApply()
	privateCaseStatement := mode == ir.DMLModeUser && value.Kind == ValueObject && vm.declaredPrivateCaseUpdate(op, vm.canonicalSObjectValueType(value))
	if mode == ir.DMLModeDefault && (vm.defaultRunAsPrivateTextUpdate(op, value) || vm.defaultRunAsReadSharingUpdate(op, value) || vm.defaultAnonymousReadLeadUpdate(op, value)) {
		results, err = vm.applyDMLWithAccessPolicy(op, value, true, externalIDField, dmlOptions, result, true, true, dmlMode, 0)
	} else if mode == ir.DMLModeDefault && dmlMode == "SYSTEM_MODE" && op == "delete" &&
		vm.testContext != nil && vm.testContext.RunAsDepth > 0 && !vm.runAsSecureDefaults() && vm.objectPermissionsDeleteInput(value) {
		results, err = vm.applyDMLWithAccessPolicy(op, value, true, externalIDField, dmlOptions, result, false, true, dmlMode, 0)
	} else {
		savedCaptured, savedExplicit := vm.runAsRecordAccessCaptured, vm.explicitUserModeDML
		vm.runAsRecordAccessCaptured = mode == ir.DMLModeUser || op == "delete" && value.Kind == ValueObject
		vm.explicitUserModeDML = mode == ir.DMLModeUser
		savedEntry := vm.dmlEntryKind
		vm.dmlEntryKind = dmlStatementEntry(mode)
		if privateCaseStatement {
			// CRUD and field checks ran above. Deliver private Case sharing
			// errors from the row check with their Salesforce DML status.
			results, err = vm.applyDMLWithAccessPolicy(op, value, true, externalIDField, dmlOptions, result, true, true, dmlMode, 0)
		} else {
			results, err = vm.applyDMLWithRecordAccess(op, value, true, externalIDField, dmlOptions, result, dmlMode, "", 0)
		}
		vm.runAsRecordAccessCaptured, vm.explicitUserModeDML, vm.dmlEntryKind = savedCaptured, savedExplicit, savedEntry
	}
	if err != nil {
		return vm.flowCoreStatementInsertError(op, value, err)
	}
	appendDurationTraceLazy(result, "apex.dml."+op, "apex.dml", traceStart, traceDurationSince(traceStartedAt), func() map[string]any {
		return vm.traceDMLArgs(op, traceRecords, len(traceRecords))
	})
	for index, dmlResult := range results {
		if !dmlResult.Success {
			vm.addVisualforceDMLPageMessages(results)
			if mode == ir.DMLModeUser && dmlResult.TriggerAddError {
				if err := vm.legacyUserModeTriggerException(op, value, results, index); err != nil {
					return err
				}
			}
			objectTypes := vm.dmlExceptionObjectTypes(value)
			if mode == ir.DMLModeUser && !dmlResult.TriggerAddError && vm.legacyAnonymousRecordTypeInsertFailure(op, dmlResult) {
				return legacyUserModeSecurityException(statementDMLException(op, results, objectTypes), "System.SecurityException")
			}
			legacyCaseSharing := privateCaseStatement && !dmlResult.TriggerAddError &&
				!apexversion.AtLeast(vm.currentSourceExecutionPolicy().APIVersion, 58) &&
				(updateRecordSharingDenied(dmlResult) || strings.HasPrefix(dmlResult.Error, runAsCrossReferenceDenial))
			if legacyCaseSharing || mode == ir.DMLModeUser && vm.legacyUserModeStatementFailure(op, value, dmlResult) {
				return legacyUserModeSecurityException(statementDMLException(op, results, objectTypes), "SecurityException")
			}
			err := statementDMLException(op, results, objectTypes)
			if dmlResult.TriggerAddError {
				return vm.qualifyAnonymousTriggerDMLException(err)
			}
			return err
		}
	}
	return nil
}

func (vm *VM) objectPermissionsDeleteInput(value Value) bool {
	if value.Kind == ValueObject {
		return strings.EqualFold(vm.canonicalSObjectValueType(value), "ObjectPermissions")
	}
	if value.Kind != ValueList || len(value.Coll.GetList()) == 0 {
		return false
	}
	for _, item := range value.Coll.GetList() {
		if item.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(item), "ObjectPermissions") {
			return false
		}
	}
	return true
}

const eventDeleteMessage = "Argument must be of internal sObject type. use deleteAsync() or deleteImmediate() instead"

// requireDeleteIDs throws for the first record without an Id, before any access
// check. The call is charged with all its rows. A single event record has its own
// error.
//
// NATIVE a missing Id in a delete, by route and access mode
// internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1K9Un0, N1K10UnRest, N1K10UnAcc 50.0-68.0
// internal/apextest/testdata/conformance/delete_without_id/org.tsv anonymous 50.0-68.0
func (vm *VM) requireDeleteIDs(value Value, mode string) error {
	if value.Kind == ValueObject && sObjectIDFromFields(value.Fields) == "" {
		if name := vm.canonicalSObjectValueType(value); vm.hasPlatformEventMetadata(name) || vm.replayDescribeStandardEvent(name) {
			return newExceptionError("System.DmlException", eventDeleteMessage)
		}
	}
	records := dmlAccessRecords(value)
	for i, record := range records {
		if record.Kind == ValueObject && sObjectIDFromFields(record.Fields) == "" {
			if err := vm.chargeDMLStatement(len(records)); err != nil {
				return err
			}
			return vm.missingDeleteIDError(i, mode)
		}
	}
	return nil
}

func (vm *VM) missingDeleteIDError(index int, mode string) error {
	exception := "System.ListException"
	if mode == "USER_MODE" && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 58) {
		exception = "System.SecurityException"
	}
	return newExceptionError(exception, "Invalid id at index "+strconv.Itoa(index)+": null")
}

// Salesforce rejects an explicitly typed delete target whose Id cannot belong
// to the target SObject before it reaches DML. Preserve that ListException
// boundary for dynamic SObject deletes; ordinary missing records still flow
// through the DML engine and retain their status-code behavior.
func (vm *VM) validateDeleteStatementIDs(value Value) error {
	// DML normalizes missing object key prefixes when it creates its engine.
	// Delete validation runs first, so normalize the shared org here as well
	// and preserve Salesforce's pre-DML invalid-ID boundary for dynamic records.
	if vm != nil && vm.Org != nil {
		storage.EnsureUniqueKeyPrefixes(vm.Org)
	}
	index := 0
	var validate func(Value) error
	validate = func(candidate Value) error {
		if candidate.Kind == ValueList {
			for _, item := range candidate.Coll.GetList() {
				if err := validate(item); err != nil {
					return err
				}
			}
			return nil
		}
		if candidate.Kind != ValueObject {
			return nil
		}
		id := sObjectIDFromFields(candidate.Fields)
		if id == "" {
			index++
			return nil
		}
		if err := validateApexIDShape(string(id)); err != nil {
			return newExceptionError("ListException", fmt.Sprintf("Invalid id at index %d: %s", index, id))
		}
		if vm != nil && vm.Org != nil {
			if objectName, ok := vm.resolveObjectName(candidate.Type); ok {
				objectName = vm.recordFeedDeleteObject(objectName, id)
				if prefix := vm.Org.Objects[objectName].Definition.KeyPrefix; prefix != "" && !strings.HasPrefix(string(id), prefix) {
					return newExceptionError("ListException", fmt.Sprintf("Invalid id at index %d: %s", index, id))
				}
			}
		}
		index++
		return nil
	}
	return validate(value)
}
func copyOrgIDSequences(in map[string]uint64) map[string]uint64 {
	if in == nil {
		return nil
	}
	out := make(map[string]uint64, len(in))
	for objectName, sequence := range in {
		out[objectName] = sequence
	}
	return out
}
func maxOrgIDSequences(left, right map[string]uint64) map[string]uint64 {
	if len(left) == 0 && len(right) == 0 {
		return nil
	}
	out := copyOrgIDSequences(left)
	if out == nil {
		out = map[string]uint64{}
	}
	for objectName, sequence := range right {
		if sequence > out[objectName] {
			out[objectName] = sequence
		}
	}
	return out
}

func repeatedInsertInstance(value Value) bool {
	rows := value.Coll.GetList()
	if len(rows) < 2 {
		return false
	}
	seen := make(map[uint64]struct{}, len(rows))
	for i := range rows {
		ref := rows[i].Ref
		if rows[i].Kind != ValueObject || ref == 0 {
			continue
		}
		if _, duplicate := seen[ref]; duplicate {
			return true
		}
		seen[ref] = struct{}{}
	}
	return false
}

// Reject null list entries
// before tracing or record conversion; scalar null retains its NPE.
func validateDMLListEntries(value Value) error {
	if value.Kind == ValueList {
		for index, item := range value.Coll.GetList() {
			if item.Kind == ValueNull {
				return newExceptionError("System.ListException", "DML statement found null SObject at position "+strconv.Itoa(index))
			}
		}
	}
	return nil
}

func (vm *VM) recordsFromValue(value Value) ([]storage.Record, []*Value, error) {
	vm.recordDMLRecordConversion(false)
	return vm.recordsFromValueUnchecked(value)
}

func (vm *VM) recordsFromValueForTrace(value Value) ([]storage.Record, []*Value, error) {
	vm.recordDMLRecordConversion(true)
	// Tracing needs the objects and row count, not the stored parents.
	return (&parentLookup{VM: vm, traceOnly: true}).recordsFromValueUnchecked(value)
}

func (vm *VM) recordsFromValueUnchecked(value Value) ([]storage.Record, []*Value, error) {
	return (&parentLookup{VM: vm}).recordsFromValueUnchecked(value)
}

func (vm *parentLookup) recordsFromValueUnchecked(value Value) ([]storage.Record, []*Value, error) {
	if value.Kind == ValueList {
		rows := savedRows(value)
		records := make([]storage.Record, 0, len(rows))
		targets := make([]*Value, 0, len(rows))
		var aliases map[uint64]Value
		shared := vm.ownRows && !recordPathOff || vm.recordsShareFields(value.Coll.GetList())
		if vm.ownRows && recordPathVerify {
			vm.verifyRecordsShareFields(value.Coll.GetList())
		}
		if len(value.Coll.GetList()) > 1 && !shared {
			aliases = vm.sObjectAliasMergeIndexForRefs(vm.sObjectAliasRefsForDMLList(value.Coll.GetList()))
		}
		for i := range rows {
			merged := rows[i]
			if shared {
				// No copy of the record holds a field that it lacks.
			} else if aliases != nil && merged.Kind == ValueObject && merged.Ref != 0 && vm.isSObjectLikeType(merged.Type) {
				if alias, ok := aliases[merged.Ref]; ok {
					mergeSObjectFieldsInto(&merged, alias)
					vm.forgetRecordViews()
				}
			} else {
				merged = vm.mergeSObjectAliasFields(merged)
				vm.forgetRecordViews()
			}
			if rows[i].Fields == nil && merged.Fields != nil {
				vm.setListElement(value, i, merged)
				vm.markSplitBackingRef(merged.Ref)
			}
			rows[i] = merged
			record, err := vm.convertSObjectRecord(&rows[i], true)
			if err != nil {
				return nil, nil, err
			}
			records = append(records, record)
			targets = append(targets, &rows[i])
		}
		return records, targets, nil
	}
	value = vm.mergeSObjectAliasFields(value)
	record, err := vm.convertSObjectRecord(&value, true)
	if err != nil {
		return nil, nil, err
	}
	return []storage.Record{record}, []*Value{&value}, nil
}
func (vm *VM) mergeSObjectAliasFields(value Value) Value {
	if value.Kind != ValueObject || value.Ref == 0 || !vm.isSObjectLikeType(value.Type) || vm.recordsShareFields([]Value{value}) {
		return value
	}
	return vm.mergeSObjectAliasFieldsByPath(value)
}

func (vm *VM) mergeSObjectAliasFieldsByPath(value Value) Value {
	merged := value
	for _, root := range vm.Globals {
		mergeSObjectAliasFieldsFromValue(root, value.Ref, &merged, make(map[uint64]bool))
	}
	for _, scope := range vm.suspendedScopes() {
		for _, root := range scope {
			mergeSObjectAliasFieldsFromValue(root, value.Ref, &merged, make(map[uint64]bool))
		}
	}
	return merged
}
func (vm *VM) sObjectAliasMergeIndex() map[uint64]Value {
	return vm.sObjectAliasMergeIndexForRefs(nil)
}
func (vm *VM) sObjectAliasRefsForDMLList(values []Value) map[uint64]struct{} {
	var refs map[uint64]struct{}
	for _, value := range values {
		if value.Kind != ValueObject || value.Ref == 0 || !vm.isSObjectLikeType(value.Type) {
			continue
		}
		if refs == nil {
			refs = make(map[uint64]struct{}, len(values))
		}
		refs[value.Ref] = struct{}{}
	}
	return refs
}
func (vm *VM) sObjectAliasMergeIndexForRefs(refs map[uint64]struct{}) map[uint64]Value {
	if vm == nil || (len(vm.Globals) == 0 && len(vm.scopeStack) == 0) {
		return nil
	}
	if refs != nil && len(refs) == 0 {
		return nil
	}
	index := make(map[uint64]Value)
	seen := make(map[uint64]bool)
	sawSObjectAlias := false
	for _, root := range vm.Globals {
		if vm.collectSObjectAliasMergeIndex(root, index, seen, refs) {
			sawSObjectAlias = true
		}
	}
	for _, scope := range vm.suspendedScopes() {
		for _, root := range scope {
			if vm.collectSObjectAliasMergeIndex(root, index, seen, refs) {
				sawSObjectAlias = true
			}
		}
	}
	if len(index) == 0 {
		if refs != nil && sawSObjectAlias {
			return index
		}
		return nil
	}
	return index
}
func (vm *VM) collectSObjectAliasMergeIndex(value Value, index map[uint64]Value, seen map[uint64]bool, refs map[uint64]struct{}) bool {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	sawSObjectAlias := false
	if value.Kind == ValueObject && value.Ref != 0 && vm.isSObjectLikeType(value.Type) {
		sawSObjectAlias = true
		shouldIndex := refs == nil
		if refs != nil {
			_, shouldIndex = refs[value.Ref]
		}
		if shouldIndex {
			merged := index[value.Ref]
			if merged.Kind == "" {
				merged = value
			} else {
				mergeSObjectFieldsInto(&merged, value)
			}
			index[value.Ref] = merged
		}
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if vm.collectSObjectAliasMergeIndex(child, index, seen, refs) {
				sawSObjectAlias = true
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if vm.collectSObjectAliasMergeIndex(child, index, seen, refs) {
				sawSObjectAlias = true
			}
		}
		for _, child := range value.Coll.GetMapKeys() {
			if vm.collectSObjectAliasMergeIndex(child, index, seen, refs) {
				sawSObjectAlias = true
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if vm.collectSObjectAliasMergeIndex(child, index, seen, refs) {
				sawSObjectAlias = true
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			if vm.collectSObjectAliasMergeIndex(child, index, seen, refs) {
				sawSObjectAlias = true
			}
		}
	}
	return sawSObjectAlias
}
func mergeSObjectFieldsInto(merged *Value, source Value) {
	if merged == nil || source.Kind != ValueObject {
		return
	}
	if merged.Fields == nil {
		merged.Fields = make(map[string]Value)
	}
	for field, fieldValue := range source.Fields {
		if isInternalSObjectField(field) {
			continue
		}
		sourceExplicit := isExplicitSObjectField(source, field)
		if _, exists := merged.Fields[field]; !exists {
			if sourceExplicit {
				setExplicitSObjectField(merged, field, fieldValue)
			} else {
				merged.Fields[field] = fieldValue
			}
			continue
		}
		if current := merged.Fields[field]; current.Kind == ValueNull && fieldValue.Kind != ValueNull {
			if sourceExplicit {
				setExplicitSObjectField(merged, field, fieldValue)
			} else {
				merged.Fields[field] = fieldValue
			}
		}
	}
}
func mergeSObjectAliasFieldsFromValue(value Value, ref uint64, merged *Value, seen map[uint64]bool) {
	if value.Ref == ref && value.Kind == ValueObject {
		mergeSObjectFieldsInto(merged, value)
		return
	}
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			mergeSObjectAliasFieldsFromValue(child, ref, merged, seen)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			mergeSObjectAliasFieldsFromValue(child, ref, merged, seen)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			mergeSObjectAliasFieldsFromValue(child, ref, merged, seen)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			mergeSObjectAliasFieldsFromValue(child, ref, merged, seen)
		}
		for _, child := range value.Coll.GetMapKeys() {
			mergeSObjectAliasFieldsFromValue(child, ref, merged, seen)
		}
	}
}
func preserveMissingExplicitNulls(record *storage.Record, previous storage.Record) {
	if record == nil || len(previous.ExplicitNulls) == 0 {
		return
	}
	for field, isNull := range previous.ExplicitNulls {
		if !isNull {
			continue
		}
		if _, ok := record.GetField(field); ok || record.HasExplicitNull(field) {
			continue
		}
		if record.ExplicitNulls == nil {
			record.ExplicitNulls = make(map[string]bool)
		}
		record.ExplicitNulls[field] = true
	}
}
func preserveMissingSystemFields(record *storage.Record, original storage.SystemFields) {
	if record == nil {
		return
	}
	if record.System.OwnerID == "" {
		record.System.OwnerID = original.OwnerID
	}
	if record.System.CreatedDate == "" {
		record.System.CreatedDate = original.CreatedDate
	}
	if record.System.CreatedByID == "" {
		record.System.CreatedByID = original.CreatedByID
	}
	if record.System.LastModifiedDate == "" {
		record.System.LastModifiedDate = original.LastModifiedDate
	}
	if record.System.LastModifiedByID == "" {
		record.System.LastModifiedByID = original.LastModifiedByID
	}
	if record.System.SystemModstamp == "" {
		record.System.SystemModstamp = original.SystemModstamp
	}
}

// recordsIncludeObject reports whether any record in a DML list is of the
// object. A list insert whose assignment is not the first element (native
// PsrFinishMixedTest.setupObjectsAssignmentLast) hides its grant the same way.
func recordsIncludeObject(records []storage.Record, object string) bool {
	for _, record := range records {
		if strings.EqualFold(record.Object, object) {
			return true
		}
	}
	return false
}

// stampedValueFromStorage materializes a stored value, stamping a Datetime with
// the week term of the user running now: a record built or read under one user
// keeps that user's hash term when another user reads its field (native
// dth_r2_stp_ab and stp_ba: recAfield).
func (vm *VM) stampedValueFromStorage(value storage.Value) Value {
	out := vmValueFromStorage(value)
	if value.Kind == storage.ValueDateTime {
		out = vm.stampDatetimeWeekTerm(out)
	}
	return out
}

// crossReferenceUpdateDenial refuses an update that names a parent the user
// cannot read. NATIVE user_lookup_update/org.tsv 50.0 62.0 67.0 68.0.
func crossReferenceUpdateDenial(stored storage.ID, allOrNone bool) dml.Result {
	id := string(stored)
	if len(id) > 15 {
		id = id[:15]
	}
	failure := dml.Result{Error: "insufficient access rights on cross-reference id: " + id, StatusCode: "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"}
	if allOrNone {
		failure.ID = stored
	}
	return failure
}
