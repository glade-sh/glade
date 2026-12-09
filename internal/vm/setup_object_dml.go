package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

const businessHoursInsertDMLMessage = "DML not allowed on BusinessHours"

// setupObjectDMLMessage returns the native System.TypeException text for DML
// on a setup object that Apex cannot write (dml_not_allowed_setup_objects).
func (vm *VM) setupObjectDMLMessage(objectName, op string) (string, bool) {
	name := strings.ToLower(strings.TrimSpace(objectName))
	switch name {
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
// validation. Partial list inserts produce failed result rows. The original
// setup object captures also return failed rows for partial single-record
// calls and partial deletes by Id from API 67.
func (vm *VM) setupObjectDMLRefusal(op string, records Value, allOrNone, idListInput bool) ([]dml.Result, error) {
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
		message, legacySetupRule := vm.setupObjectDMLMessage(objectName, op)
		if !legacySetupRule && op == "insert" {
			message, _ = vm.setupObjectInsertDMLMessage(objectName)
		}
		if message == "" {
			continue
		}
		privacyInsert := op == "insert" && strings.EqualFold(objectName, "PrivacyPolicyDefinition")
		if privacyInsert {
			if err := vm.chargeDMLStatement(len(input)); err != nil {
				return nil, err
			}
		}
		partialScalar := legacySetupRule || op == "insert" && strings.EqualFold(objectName, "AuthProvider") ||
			privacyInsert && vm.currentMethod.ClassName != "" && vm.testContext != nil
		partialLegacyRow := partialScalar && !strings.EqualFold(objectName, "BusinessHours") &&
			apexversion.AtLeast(vm.currentMethod.APIVersion, 67)
		if allOrNone || !(listRows || partialLegacyRow) {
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

// PIUserW-istest names the operation in user-mode Profile insert errors at APIs 50–52.
func (vm *VM) setupInsertRowDMLMessage(objectName, mode string) (string, bool) {
	if mode == "USER_MODE" && strings.EqualFold(objectName, "Profile") && (apexversion.Range{Since: 50, Until: 53}).Allows(vm.currentMethod.APIVersion) {
		return "DML operation INSERT not allowed on Profile", true
	}
	return vm.setupObjectInsertDMLMessage(objectName)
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
	for i, record := range records.List {
		if record.Kind == ValueObject {
			if message, ok := vm.setupInsertRowDMLMessage(vm.canonicalSObjectValueType(record), mode); ok {
				if refusals == nil {
					refusals = make([]dml.Result, len(records.List))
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
	remaining.List = make([]Value, 0, len(records.List))
	for i, record := range records.List {
		if i < len(refusals) && refusals[i].Error != "" {
			continue
		}
		remaining.List = append(remaining.List, record)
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
	if vm.currentUserBypassesRecordSharingWithPermissions("PermissionsManageUsers") {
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
