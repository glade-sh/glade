package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

const userDeleteDMLMessage = "DML operation DELETE not allowed on User"

const businessHoursInsertDMLMessage = "DML not allowed on BusinessHours"

// setupObjectDMLMessage returns the native System.TypeException text for DML
// on a setup object that Apex cannot write (dml_not_allowed_setup_objects).
func (vm *VM) setupObjectDMLMessage(objectName, op string) (string, bool) {
	name := strings.ToLower(strings.TrimSpace(objectName))
	switch name {
	case "user":
		if op == "delete" {
			return userDeleteDMLMessage, true
		}
	case "userlicense":
		switch op {
		case "insert", "upsert":
			// Anonymous code reads "INSERT" at every API; a test reads it from API 67.
			if apexversion.AtLeast(vm.currentMethod.APIVersion, 67) || vm.testContext == nil {
				return "DML operation INSERT not allowed on UserLicense", true
			}
			return "DML not allowed on UserLicense", true
		case "update":
			return "DML operation UPDATE not allowed on UserLicense", true
		default:
			return "DML operation DELETE not allowed on UserLicense", true
		}
	case "businesshours":
		if op == "insert" {
			return businessHoursInsertDMLMessage, true
		}
	case "recordtype":
		if op == "delete" {
			return "DML operation DELETE not allowed on RecordType", true
		}
		return "DML not allowed on RecordType", true
	case "profile":
		// Anonymous insert and upsert name the INSERT operation at APIs 50–52.
		if vm.testContext == nil && (op == "insert" || op == "upsert") &&
			(apexversion.Range{Since: 50, Until: 53}).Allows(vm.currentMethod.APIVersion) {
			return "DML operation INSERT not allowed on Profile", true
		}
		return "DML not allowed on Profile", true
	case "apexclass":
		return "DML not allowed on ApexClass", true
	case "apextrigger":
		return "DML not allowed on ApexTrigger", true
	case "apexlog":
		switch op {
		case "insert", "upsert":
			return "DML operation INSERT not allowed on ApexLog", true
		case "update":
			return "DML operation UPDATE not allowed on ApexLog", true
		default:
			return "DML not allowed on ApexLog", true
		}
	case "organization":
		switch op {
		case "insert", "upsert":
			return "DML operation INSERT not allowed on Organization", true
		case "delete":
			return "DML operation DELETE not allowed on Organization", true
		default:
			return "DML not allowed on Organization", true
		}
	}
	return "", false
}

// Apex insert denials observed in the G1 captures. REST describe CRUD is a
// separate surface and can permit writes for these objects.
var nativeApexInsertDeniedObjects = map[string]string{
	"additionalnumber":          "AdditionalNumber",
	"apexemailnotification":     "ApexEmailNotification",
	"apextestresult":            "ApexTestResult",
	"apextestrunresult":         "ApexTestRunResult",
	"authprovider":              "AuthProvider",
	"chatterextension":          "ChatterExtension",
	"custombrandasset":          "CustomBrandAsset",
	"emailservicesfunction":     "EmailServicesFunction",
	"externaldatauserauth":      "ExternalDataUserAuth",
	"folder":                    "Folder",
	"lightningonboardingconfig": "LightningOnboardingConfig",
	"mobilesettingsassignment":  "MobileSettingsAssignment",
	"mydomaindiscoverablelogin": "MyDomainDiscoverableLogin",
	"paymentgatewayprovider":    "PaymentGatewayProvider",
	"privacypolicydefinition":   "PrivacyPolicyDefinition",
	"prompt":                    "Prompt",
	"promptversion":             "PromptVersion",
	"threatdetectionfeedback":   "ThreatDetectionFeedback",
	"transactionsecuritypolicy": "TransactionSecurityPolicy",
}

// setupObjectDMLRefusal handles Apex object write restrictions before DML
// validation. Partial list inserts produce failed result rows. Partial scalar
// inserts return a failed row under user access for insert-only refusals.
// Legacy setup restrictions retain their own API boundaries.
func (vm *VM) setupObjectDMLRefusal(op string, records Value, allOrNone, idListInput bool, mode string) ([]dml.Result, error) {
	if vm == nil {
		return nil, nil
	}
	input := dmlAccessRecords(records)
	listRows := records.Kind == ValueList && !idListInput
	var failures []dml.Result
	for i, record := range input {
		if record.Kind != ValueObject {
			continue
		}
		objectName := vm.canonicalSObjectValueType(record)
		if records.Kind == ValueObject && op == "insert" && !allOrNone && mode == "USER_MODE" && vm.explicitRunAsDMLContext() &&
			strings.EqualFold(objectName, "ContentDocument") &&
			!vm.currentUserObjectPermission(objectName, "isCreateable") {
			if err := vm.chargeDMLStatement(len(input)); err != nil {
				return nil, err
			}
			return []dml.Result{{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: "DML operation INSERT not allowed on " + objectName}}, nil
		}
		message, legacySetupRule := vm.setupObjectDMLMessage(objectName, op)
		if !legacySetupRule && op == "insert" {
			message, _ = vm.setupObjectInsertDMLMessage(objectName)
		}
		if message == "" {
			continue
		}
		if op == "delete" && strings.EqualFold(objectName, "User") {
			if listRows && !allOrNone {
				// Partial SObject lists go through access checks and record preparation.
				continue
			}
			return nil, newExceptionError("System.TypeException", message)
		}
		partialScalar := legacySetupRule && !strings.EqualFold(objectName, "BusinessHours") &&
			apexversion.AtLeast(vm.currentMethod.APIVersion, 67)
		if !legacySetupRule && op == "insert" {
			// A scalar refusal consumes the statement and row. The privacy
			// policy refusal also charges an all-or-none list at this stage.
			if records.Kind == ValueObject || strings.EqualFold(objectName, "PrivacyPolicyDefinition") {
				if err := vm.chargeDMLStatement(len(input)); err != nil {
					return nil, err
				}
			}
			partialScalar = mode == "USER_MODE"
		}
		if allOrNone || !(listRows || partialScalar) {
			return nil, newExceptionError("System.TypeException", message)
		}
		if failures == nil {
			failures = make([]dml.Result, len(input))
		}
		failure := dml.Result{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: message}
		if op == "insert" {
			failures[i] = failure
			continue
		}
		// Other operations retain the legacy setup-object refusal.
		if op == "delete" {
			failure.StatusCode = "DELETE_FAILED"
		}
		for j := range failures {
			failures[j] = failure
		}
		break
	}
	return failures, nil
}

func (vm *VM) setupObjectInsertDMLMessage(objectName string) (string, bool) {
	if message, refused := vm.setupObjectDMLMessage(objectName, "insert"); refused {
		return message, true
	}
	if canonical := nativeApexInsertDeniedObjects[strings.ToLower(objectName)]; canonical != "" {
		return "DML not allowed on " + canonical, true
	}
	return "", false
}

// Under user access an inaccessible setup object reports the operation denial
// in its SaveResult. Writable objects in the same list keep their own outcome.
func (vm *VM) setupInsertRowDMLMessage(objectName, mode string) (string, bool) {
	// Anonymous and USER_MODE Profile insert rows name the operation at APIs 50–52.
	if strings.EqualFold(objectName, "Profile") && (mode == "USER_MODE" || vm.inTopLevelAnonymousSource()) &&
		(apexversion.Range{Since: 50, Until: 53}).Allows(vm.currentMethod.APIVersion) {
		return "DML operation INSERT not allowed on Profile", true
	}
	if strings.EqualFold(objectName, "BusinessHours") {
		_, message := vm.businessHoursDMLDenial("insert", mode)
		return message, true
	}
	message, denied := vm.setupObjectInsertDMLMessage(objectName)
	if denied && mode == "USER_MODE" && vm.explicitRunAsDMLContext() &&
		!vm.currentUserObjectPermission(objectName, "isAccessible") {
		return "DML operation INSERT not allowed on " + objectName, true
	}
	return message, denied
}

// The anonymous delete-overloads capture at APIs 50–68 used a persisted
// inactive principal. An unsaved User still goes through ordinary access checks.
func (vm *VM) inactiveUserDeleteFailures(value Value) []dml.Result {
	if value.Kind != ValueList || !vm.inTopLevelAnonymousSource() ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return nil
	}
	var failures []dml.Result
	for i, row := range value.Coll.GetList() {
		if !strings.EqualFold(vm.canonicalSObjectValueType(row), "User") {
			continue
		}
		stored, found := vm.findOrgRecord("User", sObjectIDFromFields(row.Fields))
		active, _ := stored.GetField("IsActive")
		if !found || stored.System.IsDeleted || active.Kind != storage.ValueBoolean || active.Boolean ||
			!vm.currentUserObjectPermission("User", "isAccessible") || !vm.currentUserHasAnyPermission("PermissionsManageUsers") {
			continue
		}
		if failures == nil {
			failures = make([]dml.Result, len(value.Coll.GetList()))
		}
		failures[i] = dml.Result{StatusCode: "DELETE_FAILED", Error: userDeleteDMLMessage}
	}
	return failures
}

// setupInsertRowRefusals returns the failed rows of a partial list insert, in
// input positions, and the number of rows left to save. It returns nil when
// the call is not a partial list insert or refuses no row.
//
// NATIVE setup_insert_row_refusal/org.tsv (istest and anonymous, API 62.0 and
// 67.0): each setup row fails with its own message, the other rows save, and
// the call charges one DML statement and every submitted row, also when every
// row is refused. Update, delete and upsert lists have no such rows and keep
// the setupObjectDMLRefusal list result.
func (vm *VM) setupInsertRowRefusals(op string, records Value, allOrNone, idListInput bool, mode string) (refusals []dml.Result, remaining int) {
	if vm == nil || op != "insert" || allOrNone || idListInput || records.Kind != ValueList {
		return nil, 0
	}
	for i, record := range records.Coll.GetList() {
		if record.Kind == ValueObject {
			if message, ok := vm.setupInsertRowDMLMessage(vm.canonicalSObjectValueType(record), mode); ok {
				if refusals == nil {
					refusals = make([]dml.Result, len(records.Coll.GetList()))
				}
				refusals[i] = dml.Result{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: message}
				continue
			}
		}
		remaining++
	}
	if refusals == nil {
		return nil, 0
	}
	return refusals, remaining
}

// setupInsertRowsRemaining is the list the access preflights of a partial
// insert inspect: the submitted rows without the refused setup rows. The rows
// keep their references. The list itself is detached, so the caller's list is
// only ever written through the row pipeline, which receives it whole.
func setupInsertRowsRemaining(records Value, refusals []dml.Result) Value {
	remaining := records
	remaining.Ref = 0
	remaining.SetList(make([]Value, 0, len(records.Coll.GetList())))
	for i, record := range records.Coll.GetList() {
		if i < len(refusals) && refusals[i].Error != "" {
			continue
		}
		remaining.SetList(append(remaining.Coll.GetList(), record))
	}
	return remaining
}

// setupInsertRecordFailures is the row-pipeline form of setupInsertRowRefusals.
func (vm *VM) setupInsertRecordFailures(records []storage.Record, mode string) []dml.Result {
	var failures []dml.Result
	for i, record := range records {
		message, ok := vm.setupInsertRowDMLMessage(record.Object, mode)
		if !ok {
			continue
		}
		if failures == nil {
			failures = make([]dml.Result, len(records))
		}
		failures[i] = dml.Result{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: message}
	}
	return failures
}

// Partial inserts with refused setup rows require an indexed key for
// unresolved parent relationships (PINameKey and PIParentKey in org.tsv).
func (vm *VM) setupInsertParentKeyFailures(records []storage.Record, targets []*Value) []dml.Result {
	var failures []dml.Result
	for i, record := range records {
		target := targets[i]
		if target == nil {
			continue
		}
		for _, relationship := range sortedMapKeys(target.Fields) {
			parent := target.Fields[relationship]
			if _, ok := vm.unresolvedDMLParentLookup(record, relationship, parent); !ok || sObjectIDFromFields(parent.Fields) != "" {
				continue
			}
			object, ok := vm.objectState(parent.Type)
			if !ok {
				continue
			}
			key := vm.nonIndexedParentNameKey(object.Definition, parent)
			if key == "" {
				continue
			}
			if failures == nil {
				failures = make([]dml.Result, len(records))
			}
			message := fmt.Sprintf("Field name provided, %s is not an External ID or indexed field for %s", key, object.Definition.APIName)
			failures[i] = dmlFailure("", message, "INVALID_FIELD", nil)
			break
		}
	}
	return failures
}

func (vm *VM) nonIndexedParentNameKey(definition storage.ObjectDefinition, parent Value) string {
	var key string
	for fieldName, value := range parent.Fields {
		if value.Kind == ValueNull || isInternalSObjectField(fieldName) || isDefaultedSObjectField(parent, fieldName) {
			continue
		}
		name, ok := vm.resolveFieldName(definition, fieldName)
		if !ok {
			continue
		}
		field := definition.Fields[name]
		if field.ExternalID || field.IDLookup {
			return ""
		}
		if parentRelationshipReferenceFieldCanMatch(field) {
			key = name
		}
	}
	return key
}

// setupInsertRowRuns numbers the runs of rows between refused setup rows. The
// row pipeline may fail more rows later, so the runs are keyed by target.
func setupInsertRowRuns(targets []*Value, failures []dml.Result) map[*Value]int {
	runs := make(map[*Value]int, len(targets))
	run := 0
	for i, target := range targets {
		if i < len(failures) && failures[i].Error != "" {
			run++
			continue
		}
		runs[target] = run
	}
	return runs
}

// setupInsertRowChunkEnds returns, for the rows still to save, the end index
// of each run that a refused setup row closed. It returns nil when no refused
// row separates two of the remaining rows.
func setupInsertRowChunkEnds(targets []*Value, runs map[*Value]int) []int {
	if len(runs) == 0 {
		return nil
	}
	var ends []int
	for i := 1; i < len(targets); i++ {
		if runs[targets[i]] != runs[targets[i-1]] {
			ends = append(ends, i)
		}
	}
	if ends == nil {
		return nil
	}
	return append(ends, len(targets))
}

// A sharing-enforced insert of a user into a regular group needs Manage Users.
// Leave invalid references to normal DML validation and other group types to
// their own membership rules.
func (vm *VM) groupMemberInsertAccessFailures(records []storage.Record, failures []dml.Result) []dml.Result {
	if vm.currentUserHasAnyPermission("PermissionsManageUsers") {
		return failures
	}
	for i, record := range records {
		if record.ID != "" || !strings.EqualFold(record.Object, "GroupMember") {
			continue
		}
		groupID, _ := record.GetField("GroupId")
		group, found := vm.findOrgRecord("Group", storage.ID(storageValueIDText(groupID)))
		if !found || group.System.IsDeleted || !strings.EqualFold(storageRecordStringField(group, "Type"), "Regular") {
			continue
		}
		memberID, _ := record.GetField("UserOrGroupId")
		member, found := vm.findOrgRecord("User", storage.ID(storageValueIDText(memberID)))
		if !found || member.System.IsDeleted {
			continue
		}
		if failures == nil {
			failures = make([]dml.Result, len(records))
			for j := range failures {
				failures[j].Success = true
			}
		}
		failures[i] = dmlFailure("", "insufficient access rights on cross-reference id", "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil)
	}
	return failures
}
