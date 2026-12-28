package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Native saved tests in a plain Developer org load these values through
// newSObject(null, true). Only some loaded fields take part in the user-mode
// insert check. Explicit assignments continue through the ordinary checks.
type standardInsertDefault struct {
	name        string
	value       Value
	since       int
	checkAccess bool
}

// These keys dispatch on records whose object type has already been resolved.
type materializedDMLObject string

var standardInsertDefaults = map[materializedDMLObject][]standardInsertDefault{
	"Asset": {
		{"HasLifecycleManagement", Bool(false), 50, true},
		{"SumDowntime", vmValueFromStorage(storage.DecimalValue("0.00")), 50, false},
		{"SumUnplannedDowntime", vmValueFromStorage(storage.DecimalValue("0.00")), 50, false},
		{"AverageUptimePerDay", vmValueFromStorage(storage.DecimalValue("24.00")), 50, false},
	},
	"CampaignMember": {
		{"HasResponded", Bool(false), 50, true},
		{"DoNotCall", Bool(false), 50, true},
		{"HasOptedOutOfEmail", Bool(false), 50, true},
		{"HasOptedOutOfFax", Bool(false), 50, true},
	},
	"Case": {
		{"IsClosed", Bool(false), 50, true},
	},
	"Contact": {
		{"IsEmailBounced", Bool(false), 50, true},
	},
	// Scalar and typed-list inserts name the fields in this order;
	// contentWorkspaceNameOnlyOrder covers the generic-list exception.
	"ContentWorkspace": {
		{"IsRestrictContentTypes", Bool(false), 50, true},
		{"WorkspaceType", String("R"), 50, true},
		{"IsRestrictLinkedContentTypes", Bool(false), 50, true},
		{"TagModel", String("U"), 50, true},
	},
	"ContentWorkspacePermission": {
		{"Type", String("Custom"), 50, true},
	},
	"DevopsEnvDeployment": {
		{"CheckDeployStatus", String("NEW"), 50, true},
	},
	"Event": {
		{"GroupEventType", String("0"), 50, true},
		{"IsRecurrence2", Bool(false), 50, true},
		{"IsArchived", Bool(false), 50, true},
		{"IsChild", Bool(false), 50, true},
		{"IsRecurrence2Exclusion", Bool(false), 50, true},
		{"IsGroupEvent", Bool(false), 50, true},
	},
	"LiveChatTranscript": {
		{"IsChatbotSession", Bool(false), 50, true},
	},
	"MaintenancePlan": {
		{"WorkOrderGenerationStatus", String("NotStarted"), 50, true},
	},
	"ContentVersion": {
		{"NegativeRatingCount", Int(0), 50, true},
		{"ContentSize", Int(0), 50, true},
		{"IsLatest", Bool(false), 50, true},
		{"PositiveRatingCount", Int(0), 50, true},
		{"RatingCount", Int(0), 50, true},
		{"ContentSizeLong", longIntValue(0), 66, true},
		{"PublishStatus", String("U"), 50, true},
	},
	"Lead": {
		{"DoNotCall", Bool(false), 50, false},
		{"HasOptedOutOfEmail", Bool(false), 50, false},
		{"HasOptedOutOfFax", Bool(false), 50, false},
	},
	"OperatingHours": {
		{"TimeZone", String("America/Los_Angeles"), 50, false},
	},
	"Opportunity": {
		{"HasOpenActivity", Bool(false), 50, true},
		{"HasOpportunityLineItem", Bool(false), 50, true},
		{"IsWon", Bool(false), 50, true},
		{"HasOverdueTask", Bool(false), 50, true},
		{"IsClosed", Bool(false), 50, true},
	},
	"PermissionSet": {
		{"PermissionsRunReports", Bool(false), 50, false},
		{"Type", String("Regular"), 50, true},
		{"IsOwnedByProfile", Bool(false), 50, true},
		{"IsCustom", Bool(false), 50, true},
	},
	// Native PsaLoadedProbe loadedDefaults rows (APIs 62.0-68.0) load both
	// flags; API 50.0 loads neither, so APIs 50-61 keep the earlier shape.
	// The API 67.0 and 68.0 inserts report the fields in this order.
	"PermissionSetAssignment": {
		{"IsRevoked", Bool(false), 62, true},
		{"IsActive", Bool(false), 62, true},
	},
	// Native PsaLoadedProbe loadedDefaults rows load Language and Status at
	// APIs 50.0-68.0. HasActivationRequired is absent at 50.0 and loaded at
	// 54.0, 56.0, 58.0 and 60.0 (PswHarLow, PswHarMid), 55.0 and 61.0
	// (PswLoadedEarly) and 62.0-68.0. APIs 51-53 have no row and keep the
	// earlier shape. Only the read-only Status fails the API 67.0 and 68.0
	// insert.
	"PermissionSetGroup": {
		{"HasActivationRequired", Bool(false), 54, false},
		{"Language", String("en_US"), 50, false},
		{"Status", String("Updated"), 50, true},
	},
	"Pricebook2": {
		{"IsArchived", Bool(false), 50, true},
		{"IsStandard", Bool(false), 50, true},
	},
	"PricebookEntry": {
		{"IsArchived", Bool(false), 50, true},
	},
	"Product2": {
		{"IsArchived", Bool(false), 50, true},
	},
	// return_order_loaded_defaults/org.tsv: loaded at APIs 50-68; the API 67
	// and 68 insert denies it.
	"ProductItem": {
		{"IsProduct2Serialized", Bool(false), 50, true},
	},
	"ProductTransfer": {
		{"IsProduct2Serialized", Bool(false), 50, true},
		{"ShipmentStatus", String("Shipped"), 50, true},
		{"Product2TransferRecordMode", String("SendAndReceive"), 54, true},
	},
	"Recommendation": {
		{"IsActionActive", Bool(false), 50, true},
	},
	"Swarm": {
		{"IsDedicatedChannel", Bool(false), 53, true},
	},
	"WorkforceCapacity": {
		{"IsOmni", Bool(false), 53, true},
	},
	"WorkforceCapacityUnit": {
		{"IsOmni", Bool(false), 53, true},
	},
	// null_order_setup/org.tsv: loaded at APIs 50-68; the API 67 and 68
	// insert denies them, for a clone of a loaded row too.
	"EmailTemplate": {
		{"IsBuilderContent", Bool(false), 50, true},
		{"UiType", String("Aloha"), 50, false},
	},
	"FeedComment": {
		{"IsVerified", Bool(false), 50, true},
		{"HasEntityLinks", Bool(false), 50, true},
		{"IsDeleted", Bool(false), 50, false},
		{"IsRichText", Bool(false), 50, false},
		{"Status", String("Published"), 50, false},
	},
	"FeedItem": {
		{"IsDeleted", Bool(false), 50, false},
		{"IsRichText", Bool(false), 50, false},
		{"Status", String("Published"), 50, false},
	},
	"EmailMessage": {
		{"HasAttachment", Bool(false), 50, true},
		{"IsOpened", Bool(false), 50, true},
		{"IsExternallyVisible", Bool(false), 50, true},
		{"Incoming", Bool(false), 50, false},
		{"IsBounced", Bool(false), 50, false},
		{"IsClientManaged", Bool(false), 50, false},
		{"IsDeleted", Bool(false), 50, false},
		{"IsTracked", Bool(false), 50, false},
	},
	"Group": {
		{"DoesIncludeBosses", Bool(false), 50, false},
		{"DoesSendEmailToMembers", Bool(false), 50, false},
	},
	"PayGroup": {
		{"IsDefault", Bool(false), 66, false},
		{"PayFrequency", String("None"), 67, false},
	},
	"ServiceResource": {
		{"IsActive", Bool(false), 50, false},
		{"IsCapacityBased", Bool(false), 50, false},
		{"IsOptimizationCapable", Bool(false), 50, false},
		{"ResourceType", String("T"), 50, false},
	},
	"Shipment": {
		{"IsDeleted", Bool(false), 50, false},
		{"Provider", String("FedEx"), 50, false},
		{"Status", String("Shipped"), 50, false},
		{"TotalItemsQuantity", vmValueFromStorage(storage.DecimalValue("0.00")), 50, false},
	},
	"WorkDemographic": {
		{"IsDeleted", Bool(false), 50, false},
	},
	"Workload": {
		{"WorkloadSource", String("Core"), 68, true},
		{"IsDeleted", Bool(false), 50, false},
		{"Status", String("N"), 50, false},
		{"WorkloadType", String("H"), 50, false},
		{"IsOmni", Bool(false), 53, false},
		{"AhtOutlierSensitivity", vmValueFromStorage(storage.DecimalValue("0.0")), 55, false},
		{"IsOutlierDetectionEnabled", Bool(false), 55, false},
		{"MaxPercentageOfAhtOutliers", vmValueFromStorage(storage.DecimalValue("0.0")), 55, false},
		{"MaxPercentageOfVolumeOutliers", vmValueFromStorage(storage.DecimalValue("0.0")), 55, false},
		{"VolumeOutlierSensitivity", vmValueFromStorage(storage.DecimalValue("0.0")), 55, false},
		{"TimeZone", String("GMT"), 56, false},
	},
	"ProductServiceCampaign": {
		{"StatusCategory", String("None"), 50, true},
	},
	"ProductServiceCampaignItem": {
		{"Status", String("New"), 51, false},
		{"StatusCategory", String("None"), 51, true},
	},
	// return_order_loaded_defaults/org.tsv: loaded at APIs 50-68; the API 67
	// and 68 insert denies it.
	"ReturnOrder": {
		{"StatusCategory", String("Activated"), 50, true},
	},
	"ReturnOrderLineItem": {
		{"QuantityReturned", vmValueFromStorage(storage.DecimalValue("0.00")), 50, false},
	},
	"ServiceAppointment": {
		{"StatusCategory", String("None"), 50, true},
		{"ParentRecordStatusCategory", String("None"), 50, true},
	},
	"User": {
		{"HasUserVerifiedPhone", Bool(false), 63, true},
		{"HasUserVerifiedEmail", Bool(false), 63, true},
		{"IsExtIndicatorVisible", Bool(false), 50, true},
		{"IsProfilePhotoActive", Bool(false), 50, true},
	},
	"UserRole": {
		{"MayForecastManagerShare", Bool(false), 50, true},
		{"ContactAccessForAccountOwner", String("Edit"), 50, true},
	},
	// historical_lookup_debug/workorder-parent/constructor-fields.tsv: user
	// mode rejects these three fields at APIs 50-68, and statement and
	// default partial inserts reject them at 67-68. See also
	// codeKeyedInsertDefaults.
	"WorkOrder": {
		{"IsGeneratedFromMaintenancePlan", Bool(false), 50, true},
		{"StatusCategory", String("None"), 50, true},
		{"IsClosed", Bool(false), 50, true},
	},
	"WorkOrderLineItem": {
		{"IsGeneratedFromMaintenancePlan", Bool(false), 50, true},
		{"IsClosed", Bool(false), 50, true},
		{"StatusCategory", String("None"), 50, true},
	},
}

// codeKeyedInsertDefaults lists the objects whose loaded defaults a
// default-mode insert in a test run checks when the class or trigger that
// runs the insert is saved at 67 or 68, whatever data mode it resolves to and
// whatever API the entry test class has (historical_lookup_debug/workorder-parent):
//   - cross/org.tsv:12-14 and cross-low/org.tsv:10-11: under tests saved at 50,
//     60, 66, 67 and 68, a helper and a trigger saved at 68 reject, also in
//     System.runAs of the running user; a helper saved at 60 accepts, also
//     in runAs and from @TestSetup;
//   - relay/org.tsv:10-11: under a test saved at 67 or 68, helpers saved at
//     50, 60 and 66 and a trigger saved at 60 accept, and a class saved at
//     the test API rejects, also when a helper saved at 60 calls it;
//   - origin/org.tsv:2-3: @TestSetup, @future and Queueable origins saved at
//     67 or 68 under a test saved at the same API reject; `insert as system`
//     accepts;
//   - matrix/org.tsv:6-8: anonymous Apex, with no test entry, accepts.
//
// Explicit user mode keeps its own check (constructor-fields.tsv).
var codeKeyedInsertDefaults = map[materializedDMLObject]bool{"WorkOrder": true}

// secureCodeInsertDefaults reports a test run whose inserting code is saved
// at secure defaults. A synchronous insert in a test method needs nothing
// more (cross rows). The async rows ran an @future method and a Queueable
// under a test saved at 67 or 68, so those jobs also need such an entry; other
// async kinds (batch, schedulable, flow, event subscribers) keep merge-base
// acceptance. The @TestSetup rows show code saved at the test's own API
// (origin/org.tsv:2-3 at 67-68, setup/org.tsv:2-5 at 50-67) and a helper saved
// at 60 (cross testSetupTo60); no row runs code saved at 67 or later from
// @TestSetup under a test saved before 67, so setup also needs a secure entry
// and that cell keeps merge-base acceptance.
func (vm *VM) secureCodeInsertDefaults() bool {
	if vm.testExecutionEntry == nil || !apexversion.Enabled(vm.currentSourceExecutionPolicy().APIVersion, apexversion.SecureDefaults) {
		return false
	}
	switch vm.currentAsyncKind {
	case "":
		return !vm.platformCacheSetupPhase || vm.secureTestEntryClass()
	case "Future", "Queueable":
		return vm.secureTestEntryClass()
	}
	return false
}

// secureTestEntryClass reports an entry test class saved at 67 or later.
func (vm *VM) secureTestEntryClass() bool {
	class, ok := vm.lookupClass(vm.testExecutionEntry.className)
	return ok && apexversion.Enabled(class.APIVersion, apexversion.SecureDefaults)
}

// sameUserRunAsOrNone reports a test outside runAs or inside runAs of the
// user that runs the test. The runAs rows ran as the running user only.
func (vm *VM) sameUserRunAsOrNone() bool {
	if vm.testContext == nil || vm.userRunAsDepth() == 0 {
		return true
	}
	return vm.permRunnerUserID != "" && storage.IDsEqual(storage.ID(vm.currentUserID()), storage.ID(vm.permRunnerUserID))
}

// codeKeyedLoadsInsertDefaults reports the contexts outside the plain
// saved-test inventory where a code-keyed object still loads its defaults:
// runAs of the running user, an @future or Queueable job, or a trigger body
// fired outside both, in a default Developer org with secure code. The rows
// reject these loaded fields by name there (cross/org.tsv:12-14 runAsTo68
// and trigger68, cross-low/org.tsv:10-11, origin/org.tsv:2-3). A trigger
// inside runAs or a job keeps merge-base behavior.
func (vm *VM) codeKeyedLoadsInsertDefaults() bool {
	if vm.testContext == nil || vm.testContext.SeeAllData || vm.Org == nil || vm.Org.Namespace != "" ||
		vm.currentMethod.ClassName == "" || vm.currentMethod.Namespace != "" ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return false
	}
	runAs, async := vm.userRunAsDepth() > 0, vm.currentAsyncKind != ""
	if vm.currentTrigger && vm.currentMethod.isTrigger {
		return !runAs && !async && vm.defaultDeveloperFieldPrincipal() && vm.secureCodeInsertDefaults()
	}
	if runAs == async || runAs && !vm.sameUserRunAsOrNone() {
		return false
	}
	return vm.defaultDeveloperFieldOrg() && vm.secureCodeInsertDefaults()
}

// checksLoadedInsertDefault reports whether the user-mode insert check covers
// the loaded defaults of objectName. Explicit user mode always does. A
// default-mode insert of a code-keyed object does only from secure code, as
// codeKeyedInsertDefaultFields.
func (vm *VM) checksLoadedInsertDefault(objectName string) bool {
	return vm.explicitUserModeAccess || !codeKeyedInsertDefaults[materializedDMLObject(objectName)] ||
		vm.secureCodeInsertDefaults() && vm.sameUserRunAsOrNone()
}

// codeKeyedInsertDefaultFields returns, in definition order, the loaded
// defaults that a default-mode insert from secure code rejects on record.
func (vm *VM) codeKeyedInsertDefaultFields(record Value) []string {
	if record.Kind != ValueObject {
		return nil
	}
	object := materializedDMLObject(vm.canonicalSObjectValueType(record))
	if !codeKeyedInsertDefaults[object] || !vm.secureCodeInsertDefaults() || !vm.sameUserRunAsOrNone() {
		return nil
	}
	var fields []string
	for _, def := range standardInsertDefaults[object] {
		if def.checkAccess && isImplicitCapturedInsertDefault(record, def.name) {
			fields = append(fields, def.name)
		}
	}
	return fields
}

// These loaded fields enter the insert payload when Apex reads them.
// NATIVE null_order_setup/org.tsv L4Pay istest 66.0-68.0
// NATIVE default_access/org.tsv:2-17 istest 50.0,62.0,67.0,68.0
var insertDefaultsOnRead = map[materializedDMLObject][]string{
	"PayGroup": {"IsDefault", "PayFrequency"},
}

// Mark the existing source value. A read cannot grow the record or
// replace the source that determines whether to omit a system-mode field.
const materializedDefault = "readInsertDefault"

// A map read or clone touches every loaded value, including on the source
// of a clone. A single get touches only its field.
func materializeInsertDefaults(record Value, field string) {
	loaded, ok := record.Fields[sobjectLoadedDefaultsField]
	if !ok || loaded.Kind != ValueMap {
		return
	}
	sources := loaded.Coll.GetMap()
	for _, name := range insertDefaultsOnRead[materializedDMLObject(record.Type)] {
		if field != "" && !strings.EqualFold(field, name) {
			continue
		}
		key := mapKey(String(strings.ToLower(name)))
		if source, ok := sources[key]; ok && !isExplicitSObjectField(record, name) {
			source.Runtime = materializedDefault
			sources[key] = source
		}
	}
}

type insertDefaultRoute uint8

const (
	insertStatementDefaults insertDefaultRoute = iota
	insertDatabaseDefaults
	insertDatabaseWithFlag
	upsertStatementDefaults
)

// A saved default can be absent from the anonymous field inventory.
// NATIVE anonymous_insert_defaults/org.tsv:10-13 anonymous 50.0,62.0,67.0,68.0
func (vm *VM) anonymousInsertDefaultHidden(object, name string) bool {
	fields := insertDefaultsOnRead[materializedDMLObject(object)]
	if !slices.Contains(fields, name) || !vm.inAnonymousBlockSource() {
		return false
	}
	def, field, found := vm.sObjectFieldDefinition(object, name)
	if !found || def.CompleteFieldSnapshot || storage.FieldFlagValue(field.Accessible, true) {
		return false
	}
	configured, _ := storage.StandardAPI68ConfiguredField(def, name)
	return !configured && !field.DefaultValueFromMetadata
}

// NATIVE anonymous_insert_defaults/org.tsv:2-9 anonymous 50.0,62.0,67.0,68.0
func (vm *VM) materializedInsertFields(record Value, objectName string, route insertDefaultRoute) []string {
	onRead := insertDefaultsOnRead[materializedDMLObject(objectName)]
	checkOwner := route == insertDatabaseWithFlag && objectName == "Group"
	if (!checkOwner && len(onRead) == 0) || route == upsertStatementDefaults ||
		!apexversion.Enabled(vm.currentSourceAPIVersion(), apexversion.SecureDefaults) ||
		vm.inAnonymousBlockSource() || vm.currentTrigger || vm.triggerDepth != 0 ||
		vm.currentAsyncKind != "" || !vm.sameUserRunAsOrNone() {
		return nil
	}
	// A loaded owner is checked even when no field has been read.
	if checkOwner && isLoadedSObjectDefault(record, "OwnerId") && !isExplicitSObjectField(record, "OwnerId") &&
		!vm.stripInaccessibleIntrinsicFieldPermission(objectName, "OwnerId", "isCreateable") {
		return []string{"OwnerId"}
	}
	var fields []string
	for _, name := range onRead {
		source := record.Fields[sobjectLoadedDefaultsField].Coll.GetMap()[mapKey(String(strings.ToLower(name)))]
		if source.Runtime == materializedDefault || isExplicitSObjectField(record, name) {
			fields = append(fields, name)
		}
	}
	return fields
}

// codeKeyedInsertDefaultFailures gives each rejected row its own failure and
// leaves the other rows nil. It reports no rejection when the insert resolves
// to user mode and some row is not rejected: the user-mode check then keeps
// every row, including the others' field checks.
func (vm *VM) codeKeyedInsertDefaultFailures(value Value, dmlMode string, route insertDefaultRoute) ([]*dml.Result, int) {
	if failures, denied := vm.entryKeyedInsertDefaultFailures(value, route); denied > 0 {
		return failures, denied
	}
	records := dmlAccessRecords(value)
	failures := make([]*dml.Result, len(records))
	denied := 0
	for i, record := range records {
		if fields := vm.codeKeyedInsertDefaultFields(record); len(fields) > 0 {
			failure := userModeFieldDMLRowFailure("insert", vm.canonicalSObjectValueType(record), record, fields)
			failures[i] = &failure
			denied++
		}
	}
	if denied == 0 || dmlMode == "USER_MODE" && denied < len(records) {
		return nil, 0
	}
	return failures, denied
}

// codeKeyedInsertDefaultDenial is the all-or-none form: the first rejected row
// raises the field-access DmlException at its position.
func (vm *VM) codeKeyedInsertDefaultDenial(value Value, dmlMode string, route insertDefaultRoute) error {
	if err := vm.entryKeyedInsertDefaultDenial(value, route); err != nil {
		return err
	}
	failures, _ := vm.codeKeyedInsertDefaultFailures(value, dmlMode, route)
	records := dmlAccessRecords(value)
	for index, failure := range failures {
		if failure != nil {
			return userModeFieldDMLException("insert", vm.canonicalSObjectValueType(records[index]), records[index], failure.Fields, index)
		}
	}
	return nil
}

// entryKeyedInsertDefaults are objects whose loaded defaults a default-mode
// insert in a test rejects by the API of the test class the run entered, not
// by the API of the code that builds or inserts the record:
//
// NATIVE parent-create-route lookup_parent_create_loaded/org.tsv:8-10 istest 66.0,67.0,68.0
// NATIVE parent-create-legacy lookup_parent_create_loaded/org.tsv:14-15 istest 60.0,66.0
//   - PcrRouteTest relayTo60 and builtHereInsertedAt60: under a test saved at
//     67 or 68, a record built in, or built here and inserted by, a helper
//     saved at 60 is rejected on the loaded fields;
//   - PcrRouteTest relayTo68 at 66 and PcrLegacyTest relayTo68 at 60 and 66:
//     under a test saved below 67, a helper saved at 68 that builds and
//     inserts the record saves it (or fails on its required fields);
//   - runAsSelf: inside System.runAs of the test user the insert is rejected;
//   - mixedRows: an all-or-none insert whose first row is fresh and whose
//     second is loaded reports the rejection at index 0; the partial form
//     fails the fresh row on its own errors and the loaded row on its fields.
//
// NATIVE child-insert-loaded lookup_child_insert_loaded/org.tsv:12-25 istest 67.0,68.0
// NATIVE loaded-cells lookup_loaded_cells/org.tsv:2-11 istest 67.0,68.0
// NATIVE child-insert-routes lookup_child_insert_routes/org.tsv:2-5 istest 67.0,68.0
//   - runAs of the test user or of another System Administrator, a test with
//     SeeAllData=true, Test.startTest, with and without sharing, @TestSetup
//     and a scalar `upsert` of a new loaded record are all rejected.
//
// ProductItem is not here: return_order_loaded_widening/org.tsv:13-16 has a
// helper saved at 60 save a loaded ProductItem under a test saved at 67 and
// 68 (catalogSuppliedInsertDefaults keys it by the inserting code). Async
// jobs and package runAs have no row; they keep merge-base behavior.
var entryKeyedInsertDefaults = map[materializedDMLObject]bool{
	"ContentWorkspace":           true,
	"ContentWorkspacePermission": true,
	"DevopsEnvDeployment":        true,
	"EmailMessage":               true,
	"EmailTemplate":              true,
	"FeedComment":                true,
	"LiveChatTranscript":         true,
	"Recommendation":             true,
	"Swarm":                      true,
}

// entryKeyedInsertDefaultRoute reports a synchronous test run, outside
// package runAs and nested runAs, by an administrator of a default Developer
// org: the route the entry-keyed rows ran on, at every entry API.
func (vm *VM) entryKeyedInsertDefaultRoute(object string) bool {
	if vm == nil || !entryKeyedInsertDefaults[materializedDMLObject(object)] || vm.explicitUserModeAccess ||
		vm.testContext == nil || vm.testExecutionEntry == nil || vm.testContext.PackageRunAsDepth != 0 ||
		vm.userRunAsDepth() > 1 || vm.currentAsyncKind != "" || vm.Org == nil || vm.Org.Namespace != "" ||
		vm.currentMethod.Namespace != "" {
		return false
	}
	return vm.defaultDeveloperFieldPrincipal()
}

// entryKeyedInsertDefaultAPI returns the entry test class API when the route
// rejects loaded defaults (67.0 or 68.0), or "".
func (vm *VM) entryKeyedInsertDefaultAPI(object string) string {
	if !vm.entryKeyedInsertDefaultRoute(object) {
		return ""
	}
	class, ok := vm.lookupClass(vm.testExecutionEntry.className)
	if !ok || !(apexversion.Range{Since: 67, Until: 69}).Allows(class.APIVersion) {
		return ""
	}
	return class.APIVersion
}

// contentWorkspaceNameOnlyOrder is the field order of a ContentWorkspace row
// inserted in a generic List<SObject> whose only explicit fields are Name and
// ShouldAddCreatorMembership, the fields the captures' builders fill
// (lookup_loaded_cells/org.tsv:2-11 control, orderA-C, startStop, setupOrigin;
// lookup_child_insert_loaded CrWorkspaceImageTest oneOmitted). A scalar, a
// typed List<ContentWorkspace> and rows that also set WorkspaceImageId use
// the definition order (typedCast, typedList, CrWorkspaceImageTest grid).
var contentWorkspaceNameOnlyOrder = []string{"IsRestrictContentTypes", "IsRestrictLinkedContentTypes", "WorkspaceType", "TagModel"}

// entryKeyedInsertDefaultFields returns the loaded defaults that reject
// record, in native order. generic reports a List<SObject> insert.
func (vm *VM) entryKeyedInsertDefaultFields(record Value, generic bool, route insertDefaultRoute) []string {
	if record.Kind != ValueObject {
		return nil
	}
	objectName := vm.canonicalSObjectValueType(record)
	if vm.entryKeyedInsertDefaultAPI(objectName) == "" {
		return vm.materializedInsertFields(record, objectName, route)
	}
	var fields []string
	for _, name := range insertDefaultFieldOrder(record, objectName, generic) {
		if isImplicitCapturedInsertDefault(record, name) {
			fields = append(fields, name)
		}
	}
	return fields
}

// insertDefaultFieldOrder lists the checked loaded defaults of objectName in
// the order a rejection names them, for the entry-keyed route and for
// user-mode DML alike:
//
// NATIVE pcr-user-order lookup_parent_create_loaded/org.tsv:2-7 istest 58.0,62.0,65.0,66.0,67.0,68.0
// (PcrLoadedTest contentWorkspace u1: `insert as user` of a List<SObject>
// row filled with Name names IsRestrictContentTypes,IsRestrictLinkedContentTypes,WorkspaceType,TagModel).
func insertDefaultFieldOrder(record Value, objectName string, generic bool) []string {
	defs := standardInsertDefaults[materializedDMLObject(objectName)]
	if objectName == "ContentWorkspace" && generic && !slices.ContainsFunc(explicitSObjectFieldNamesInInsertionOrder(record), func(field string) bool {
		return !strings.EqualFold(field, "Name") && !strings.EqualFold(field, "ShouldAddCreatorMembership")
	}) {
		return contentWorkspaceNameOnlyOrder
	}
	names := make([]string, 0, len(defs))
	for _, def := range defs {
		if def.checkAccess {
			names = append(names, def.name)
		}
	}
	return names
}

func genericSObjectList(value Value) bool {
	if value.Kind != ValueList {
		return false
	}
	element, _ := collectionElementType(runtimeObjectType(value))
	return strings.EqualFold(element, "SObject")
}

// entryKeyedInsertDefaultFailures gives each rejected row its own failure.
func (vm *VM) entryKeyedInsertDefaultFailures(value Value, route insertDefaultRoute) ([]*dml.Result, int) {
	generic := genericSObjectList(value)
	records := dmlAccessRecords(value)
	failures := make([]*dml.Result, len(records))
	denied := 0
	for i, record := range records {
		if fields := vm.entryKeyedInsertDefaultFields(record, generic, route); len(fields) > 0 {
			failure := userModeFieldDMLRowFailure("insert", vm.canonicalSObjectValueType(record), record, fields)
			failures[i] = &failure
			denied++
		}
	}
	if denied == 0 {
		return nil, 0
	}
	return failures, denied
}

// entryKeyedInsertDefaultDenial is the all-or-none form. Native rows report
// the first rejected row's fields at index 0 even when an earlier row is
// fresh (PcrRouteTest mixedRows at 67.0 and 68.0).
func (vm *VM) entryKeyedInsertDefaultDenial(value Value, route insertDefaultRoute) error {
	failures, _ := vm.entryKeyedInsertDefaultFailures(value, route)
	records := dmlAccessRecords(value)
	for index, failure := range failures {
		if failure != nil {
			return userModeFieldDMLException("insert", vm.canonicalSObjectValueType(records[index]), records[index], failure.Fields, 0)
		}
	}
	return nil
}

// The catalog already supplies these read-only values, and these objects
// record no configured-field snapshot. Native rows show the loaded value
// itself denying the API 67 and 68 insert, so it is marked as the captured
// default there. Below API 67 only catalogUserModeInsertDefaults checks them
// under USER_MODE. return_order_loaded_defaults/org.tsv.
var catalogSuppliedInsertDefaults = map[materializedDMLObject]string{
	"ProductItem":                "IsProduct2Serialized",
	"ProductServiceCampaignItem": "StatusCategory",
}

// The catalog also supplies the loaded values of these objects, which record
// no configured-field snapshot. The captured value marks the field only when
// project metadata configured neither a default nor picklist values and the
// value is unchanged. Unlike catalogSuppliedInsertDefaults, a record loaded
// below API 67 keeps the merge-base write when a later insert runs at 67 or
// 68: no row loads these objects below 67 and inserts them at 67 or later.
//
// NATIVE maintenance-plan-loaded lookup_maintenance_loaded/org.tsv:57-58,76-77,95-96,114-115 istest 67.0,68.0
// (a loaded MaintenancePlan fails on WorkOrderGenerationStatus; at 50.0-66.0
// the same rows reach the fresh-row validation, org.tsv:40-56)
// NATIVE parent-create-loaded lookup_parent_create_loaded/org.tsv:6-7 istest 67.0,68.0
// (PcrLoadedTest swarm and devopsEnvDeployment fail on IsDedicatedChannel and
// CheckDeployStatus)
//
// NATIVE ptr-statements lookup_product_transfer_loaded/org.tsv:2-9 istest 50.0-68.0
// ProductTransfer's loaded IsProduct2Serialized and (from 54)
// Product2TransferRecordMode join ShipmentStatus in every rejection: explicit
// USER_MODE at 50-66 and every insert form at 67-68.
var unsnapshottedInsertDefaults = map[materializedDMLObject]bool{
	"DevopsEnvDeployment": true,
	"EmailMessage":        true,
	"EmailTemplate":       true,
	"FeedComment":         true,
	"MaintenancePlan":     true,
	"ProductTransfer":     true,
	"Swarm":               true,
}

// scalarLoadedInsertDefaults are objects whose only rows insert one untouched
// loaded record with a bare default-mode statement in a plain saved @IsTest
// class, outside runAs, triggers and async code:
//
// NATIVE lkm-loaded lookup_model_loaded/org.tsv:2-20 istest 50.0-68.0
// LkmProbeTest o_CampaignMember and o_Event loadedInsert: at 67.0 and 68.0
// CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY on the checked fields; at 50.0-66.0
// the insert reaches the fresh-row validation (CampaignId, DurationInMinutes).
//
// The lookup grid adds the list of loaded rows with written values (below).
// Every other shape keeps the merge-base insert: a list of untouched rows
// (singleton, several or mixed), partial or USER_MODE DML, a scalar record
// with any explicit field (typed or dynamic, null or not), a list row with
// only null writes, a clone, another class or sharing mode in
// the call chain, mixed APIs, triggers, runAs, SeeAllData and async code
// (MERGE-BASE PIN TestLookupScalarLoadedShapesKeepMergeBase and
// TestSavedLookupDeferredSweepShapesKeepMergeBase: no row captures them).
var scalarLoadedInsertDefaults = map[materializedDMLObject]bool{
	"CampaignMember": true,
	"Event":          true,
}

func (vm *VM) scalarLoadedInsertShape(objectName string, record Value, defaultAllOrNone bool) bool {
	if !scalarLoadedInsertDefaults[materializedDMLObject(objectName)] {
		return true
	}
	// Every row inserts with the DML statement (LkmProbeTest `insert row`,
	// OracleNullOrder.insertRows `insert rows`); Database.insert keeps merge
	// base (MERGE-BASE PIN TestLookupScalarLoadedShapesKeepMergeBase).
	// No CampaignMember or Event row inserts from @TestSetup or with a
	// project trigger or flow on the object.
	if !defaultAllOrNone || !vm.dmlStatementCheck || vm.explicitUserModeAccess || vm.testContext == nil || vm.platformCacheSetupPhase ||
		vm.testContext.RunAsDepth != 0 || vm.testContext.SeeAllData || vm.testContext.Draining ||
		vm.currentAsyncKind != "" || vm.savedRequestAPI() == "" {
		return false
	}
	if _, def, ok := vm.sObjectDefinitionForRead(objectName); !ok || len(def.FlowRules) != 0 ||
		len(vm.triggersForOperation(def.APIName, triggerTimingBefore, "insert")) != 0 ||
		len(vm.triggersForOperation(def.APIName, triggerTimingAfter, "insert")) != 0 {
		return false
	}
	if _, cloned := record.Fields[sobjectCloneMarkerField]; cloned {
		return false
	}
	explicit := false
	for _, flag := range record.Fields[sobjectExplicitFieldsField].Coll.GetMap() {
		if flag.Kind == ValueBool && flag.Bool {
			explicit = true
			break
		}
	}
	if vm.userModeSingleRecord {
		return !explicit
	}
	// NATIVE grid-lists lookup_grid_loaded_lists/org.tsv:3-4,6-7,9-10,12-13 istest 67.0,68.0
	// NATIVE grid-lists-low lookup_grid_loaded_lists/org.tsv:2,5,8,11 istest 66.0
	// (CampaignMember.LeadId, Event.WhatId/WhoId, ExternalEventMapping.EventId
	// built by OracleNullOrder): a generic list of two or three loaded rows,
	// every one otherwise complete for insert (OracleNullOrder.build writes
	// every required input; the null-lookup row 0 of a CampaignMember list
	// has no member because its Contact parent fails at 67-68), fails on the
	// checked fields with a bare insert at 67-68 and reaches the setup at 66.
	// A singleton list, a list of four or more rows, and a list with any row
	// that is fresh, cloned or leaves a required input unset (for example a
	// CampaignMember that writes only Status or an Event that writes only
	// Subject) keep merge base (MERGE-BASE PIN
	// TestLookupScalarLoadedShapesKeepMergeBase).
	return vm.userModeGenericList && vm.loadedListComplete(objectName)
}

// loadedListComplete reports a captured grid list (loadedGridShapes): two
// or three loaded, uncloned rows of objectName, each complete for insert.
func (vm *VM) loadedListComplete(objectName string) bool {
	rows := vm.userModeDMLRecords
	shape, ok := loadedGridShapes[materializedDMLObject(objectName)]
	if !ok {
		return false
	}
	for _, row := range rows {
		loaded := row.Fields[sobjectLoadedDefaultsField]
		if _, cloned := row.Fields[sobjectCloneMarkerField]; cloned || loaded.Kind != ValueMap || len(loaded.Coll.GetMap()) == 0 ||
			!strings.EqualFold(vm.canonicalSObjectValueType(row), objectName) ||
			!vm.inputsWritten(objectName, row, loadedListRequiredInputs[materializedDMLObject(objectName)], true) {
			return false
		}
	}
	valued := func(row Value, field string) bool {
		_, value, ok := objectFieldValue(row, field)
		return ok && value.Kind != ValueNull
	}
	unset := func(fields []string, rows ...Value) bool {
		for _, row := range rows {
			for _, field := range fields {
				if valued(row, field) {
					return false
				}
			}
		}
		return true
	}
	switch len(rows) {
	case 2:
		return shape.parentRows && unset(shape.lookups, rows...)
	case 3:
		if !unset(shape.unsetRow0, rows[0]) {
			return false
		}
		for i, lookup := range shape.lookups {
			others := append(append([]string{}, shape.lookups[:i]...), shape.lookups[i+1:]...)
			_, value, written := objectFieldValue(rows[0], lookup)
			if written && value.Kind == ValueNull && isExplicitSObjectField(rows[0], lookup) &&
				valued(rows[1], lookup) && valued(rows[2], lookup) && unset(others, rows...) {
				return true
			}
		}
	}
	return false
}

// loadedGridShapes are the lists OracleNullOrder inserts
// (saved_lookup_inputs/OracleNullOrder.cls) for the grid rows: the three
// child rows of a probed lookup (childBuild, :117-149: row 0 puts the lookup
// null, rows 1-2 put a parent, no other probed lookup is written; a
// CampaignMember row 0 has no ContactId because its Contact parent fails at
// 67-68, lookup_grid_loaded_lists/org.tsv:3-4) and, for parentRows, the two
// parent rows createParents inserts (:270-283, no probed lookup written;
// ExternalEventMapping.EventId, org.tsv:12-13). Every other list shape keeps
// merge base (MERGE-BASE PIN TestLookupScalarLoadedShapesKeepMergeBase).
var loadedGridShapes = map[materializedDMLObject]struct {
	lookups, unsetRow0 []string
	parentRows         bool
}{
	"CampaignMember": {lookups: []string{"LeadId"}, unsetRow0: []string{"ContactId"}},
	"Event":          {lookups: []string{"WhatId", "WhoId"}, parentRows: true},
}

// loadedListRequiredInputs are the inputs a native insert of these objects
// requires beyond Glade's required fields; each group needs one non-null
// value.
//
// NATIVE lkm-plain lookup_model_loaded/org.tsv:2-20 istest 50.0-68.0
// LkmProbeTest plainInsert: an Event fails REQUIRED_FIELD_MISSING on
// DurationInMinutes, and a CampaignMember on "either the member id or the
// campaign id" at every API.
var loadedListRequiredInputs = map[materializedDMLObject][][]string{
	"CampaignMember": {{"CampaignId"}},
	"Event":          {{"DurationInMinutes"}},
}

// inputsWritten reports a non-null value in each group of inputs and, with
// required, in every field insert validation requires.
func (vm *VM) inputsWritten(objectName string, record Value, groups [][]string, required bool) bool {
	_, def, ok := vm.sObjectDefinitionForRead(objectName)
	if !ok {
		return false
	}
	valued := func(name string) bool {
		_, value, ok := objectFieldValue(record, name)
		return ok && value.Kind != ValueNull
	}
	for name, field := range def.Fields {
		if required && dml.IsRequiredField(def, name, field) && !valued(name) {
			return false
		}
	}
	for _, group := range groups {
		if !slices.ContainsFunc(group, valued) {
			return false
		}
	}
	return true
}

// Native rows also show these loaded defaults in a runAs block for the test
// user and in a SeeAllData=true saved test. return_order_loaded_defaults/org.tsv.
var loadedInsertDefaultRoutes = map[materializedDMLObject]bool{
	"ReturnOrder": true,
}

// loadedDefaultPutReadOnly lists loaded defaults whose dynamic put throws
// "Field X is not editable" in saved test code, whether the value is null or
// the loaded value itself. No row puts these fields on a record that did not
// load them, or below the listed APIs; those keep merge-base acceptance.
//
// NATIVE ptr-explicit lookup_product_transfer_loaded/org.tsv:10-14 istest 60.0,62.0,66.0,67.0,68.0
// NATIVE lcx-listed-null lookup_loaded_cells/org.tsv:4-5 istest 67.0,68.0
var loadedDefaultPutReadOnly = map[materializedDMLObject]struct {
	fields []string
	apis   apexversion.Range
}{
	"ContentWorkspace": {[]string{"WorkspaceType"}, apexversion.Range{Since: 67, Until: 69}},
	"ProductTransfer":  {[]string{"ShipmentStatus", "Product2TransferRecordMode", "IsProduct2Serialized"}, apexversion.Range{Since: 60, Until: 69}},
}

func (vm *VM) loadedDefaultDynamicPutReadOnly(record Value, field string) bool {
	rule, ok := loadedDefaultPutReadOnly[materializedDMLObject(vm.canonicalSObjectValueType(record))]
	if !ok || vm.testContext == nil || vm.currentMethod.ClassName == "" && !vm.currentTrigger ||
		!rule.apis.Allows(vm.currentSourceExecutionPolicy().APIVersion) ||
		!slices.ContainsFunc(rule.fields, func(name string) bool { return strings.EqualFold(name, field) }) {
		return false
	}
	return isLoadedSObjectDefault(record, field)
}

const capturedInsertDefaultSource = "capturedInsert"

// A catalog-supplied default loaded below API 67. The rows deny its insert
// when the class that runs the DML is at API 67 or 68, whatever API loaded
// it. return_order_loaded_widening/org.tsv lines 12-16.
const capturedCatalogInsertDefaultSource = "capturedCatalogInsert"

// catalogInsertDefaultDenied reports a catalog-supplied default loaded below
// API 67 that a default-mode insert at API 67 or 68 denies, or that an
// explicit USER_MODE insert denies at the APIs in catalogUserModeInsertDefaults.
// Other objects keep merge-base behavior under explicit USER_MODE.
func (vm *VM) catalogInsertDefaultDenied(record Value, objectName, field string) bool {
	if catalogSuppliedInsertDefaults[materializedDMLObject(objectName)] != field || isExplicitSObjectField(record, field) {
		return false
	}
	source := record.Fields[sobjectLoadedDefaultsField].Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
	if source.Kind != ValueString || source.Text != capturedCatalogInsertDefaultSource {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if vm.explicitUserModeAccess {
		apis, ok := catalogUserModeInsertDefaults[materializedDMLObject(objectName)]
		return ok && apis.Allows(api) && vm.explicitUserModeStatement && vm.userModeGenericList && len(vm.userModeDMLRecords) == 1
	}
	major, ok := apexversion.Major(api)
	return ok && (major == 67 || major == 68)
}

// catalogUserModeInsertDefaults are catalog-supplied defaults, loaded below
// API 67, that `insert as user` rejects at the listed APIs.
//
// NATIVE pcr-user-productitem lookup_parent_create_loaded/org.tsv:2-5 istest 58.0,62.0,65.0,66.0
// PcrLoadedTest productItem u1: a List<SObject> of one loaded ProductItem
// fails CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY on IsProduct2Serialized (s1, a1,
// y1 and the partial form fail on the fresh row instead). No row covers
// 50.0-57.0; those keep merge-base acceptance. The rows use the `insert as
// user` statement on a one-row List<SObject>; other row counts, Database.insert with
// AccessLevel.USER_MODE and a scalar row keep merge-base acceptance
// (MERGE-BASE PIN TestReturnOrderLoadedDefaultsUncapturedRoutes
// productItemUserModeAt66: no row captures that shape).
var catalogUserModeInsertDefaults = map[materializedDMLObject]apexversion.Range{
	"ProductItem": {Since: 58, Until: 67},
}

// userModeLoadedInsertRows lists, for the objects whose loaded defaults the
// lookup setup rows added, the explicit USER_MODE inserts captured checking
// those defaults. Each rule is a conjunction: the object, the API interval,
// a List<SObject> input of the captured row count (rows), and the statement
// form (statementOnly: `insert as user`; otherwise also Database.insert with
// AccessLevel.USER_MODE). An object with no interval has no USER_MODE row.
//
// NATIVE pcr-user-u1 lookup_parent_create_loaded/org.tsv:2-7 istest 58.0,62.0,65.0,66.0,67.0,68.0
// PcrLoadedTest u1: `insert as user` of a List<SObject> of one loaded row
// fails on the checked fields for ContentWorkspace, ContentWorkspacePermission,
// LiveChatTranscript and Swarm at every captured API, and for
// DevopsEnvDeployment at 65.0-68.0 (ABSENT at 58.0 and 62.0, org.tsv:2-3).
// No row runs below 58.0, at 63.0-64.0 for DevopsEnvDeployment, or with a
// scalar row or Database.insert.
//
// NATIVE ptr-statements lookup_product_transfer_loaded/org.tsv:2-9 istest 50.0,55.0,60.0,61.0,62.0,66.0,67.0,68.0
// PtrBodies.statements: `insert as user` and Database.insert(rows,
// AccessLevel.USER_MODE) of a List<SObject> of two loaded ProductTransfer
// rows fail on the checked fields at every captured API; the denial is the
// same on both sides of each uncaptured API. No row inserts a scalar.
//
// CampaignMember, Event, MaintenancePlan, Recommendation, WorkforceCapacity,
// WorkforceCapacityUnit and Workload have no USER_MODE row. Every uncaptured
// USER_MODE insert of these objects keeps the merge-base result, which never
// loaded the fields (MERGE-BASE PIN TestLookupUserModeLoadedKeepsMergeBase).
var userModeLoadedInsertRows = map[materializedDMLObject]struct {
	apis          apexversion.Range
	statementOnly bool
	rows          int
}{
	"CampaignMember":             {},
	"ContentWorkspace":           {apexversion.Range{Since: 58, Until: 69}, true, 1},
	"ContentWorkspacePermission": {apexversion.Range{Since: 58, Until: 69}, true, 1},
	"DevopsEnvDeployment":        {apexversion.Range{Since: 65, Until: 69}, true, 1},
	"EmailMessage":               {},
	"EmailTemplate":              {},
	"Event":                      {},
	"FeedComment":                {},
	"LiveChatTranscript":         {apexversion.Range{Since: 58, Until: 69}, true, 1},
	"MaintenancePlan":            {},
	"ProductTransfer":            {apexversion.Range{Since: 50, Until: 69}, false, 2},
	"Recommendation":             {},
	"Swarm":                      {apexversion.Range{Since: 58, Until: 69}, true, 1},
	"WorkforceCapacity":          {},
	"WorkforceCapacityUnit":      {},
	"Workload":                   {},
}

// userModeIgnoresLoadedInsertDefaults reports an explicit USER_MODE insert
// of an object in userModeLoadedInsertRows on a shape no row captured. Its
// loaded defaults are then neither checked nor written, as at merge base.
func (vm *VM) userModeIgnoresLoadedInsertDefaults(objectName string) bool {
	rule, listed := userModeLoadedInsertRows[materializedDMLObject(objectName)]
	if !listed || !vm.explicitUserModeAccess {
		return false
	}
	if rule.apis.Since == 0 || !rule.apis.Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return true
	}
	return !vm.userModeGenericList || len(vm.userModeDMLRecords) != rule.rows || rule.statementOnly && !vm.explicitUserModeStatement
}

// standardInsertDefaultAPI returns the source API of a saved test that loads
// and checks the object's captured defaults, or "" on any other route.
func (vm *VM) standardInsertDefaultAPI(object string) string {
	if api := vm.plainDeveloperApexInventoryAPI(); api != "" {
		return api
	}
	if vm == nil || !loadedInsertDefaultRoutes[materializedDMLObject(object)] || vm.currentClass == "" {
		return ""
	}
	if _, captured := vm.plainDeveloperSavedDescribeAPI(); !captured {
		return ""
	}
	// The rows run as the test user again; another runAs user is uncaptured.
	if vm.testContext.RunAsDepth > 0 && !vm.adminSameUserRunAs(vm.currentMethod.APIVersion) {
		return ""
	}
	return vm.currentMethod.APIVersion
}

func (vm *VM) loadStandardInsertDefaults(record *Value, definition storage.ObjectDefinition) {
	defaults := standardInsertDefaults[materializedDMLObject(record.Type)]
	if len(defaults) == 0 {
		return
	}
	source := vm.standardInsertDefaultAPI(record.Type)
	if entry := vm.entryKeyedInsertDefaultAPI(record.Type); entry != "" {
		source = entry
	}
	if source == "" && vm.loadedDefaultsAdminRunAs(record.Type) {
		source = vm.currentMethod.APIVersion
	}
	if source == "" && codeKeyedInsertDefaults[materializedDMLObject(record.Type)] && vm.codeKeyedLoadsInsertDefaults() {
		source = vm.currentMethod.APIVersion
	}
	api, ok := apexversion.Major(source)
	if !ok || api > 68 {
		return
	}
	for _, def := range defaults {
		if api < def.since {
			continue
		}
		if name, current, exists := objectFieldValue(*record, def.name); exists {
			// The catalog may already have supplied the captured value. Only
			// apply its DML behavior when the pre-overlay snapshot proves
			// the field came from the catalog and still has that value.
			field := definition.Fields[name]
			configured, recorded := storage.StandardAPI68ConfiguredField(definition, name)
			catalogSupplied := !recorded && catalogSuppliedInsertDefaults[materializedDMLObject(record.Type)] == def.name
			if catalogSupplied || !recorded && unsnapshottedInsertDefaults[materializedDMLObject(record.Type)] {
				configured, recorded = false, true
			}
			if !recorded || configured || definition.CompleteFieldSnapshot || field.DefaultValueFromMetadata ||
				field.PicklistValuesConfigured || !current.Equal(def.value) {
				continue
			}
			if catalogSupplied && api < 67 {
				// Loaded below API 67, the value keeps its merge-base DML
				// write. Only a later API 67 or 68 insert denies it.
				markLoadedSObjectDefaultSource(record, def.name, String(capturedCatalogInsertDefaultSource))
				continue
			}
		} else {
			putVMFieldPath(*record, def.name, def.value)
		}
		markLoadedSObjectDefaultSource(record, def.name, String(capturedInsertDefaultSource))
	}
}

// A User constructed with defaults keeps its loaded access checks when
// a saved test enters runAs to insert the setup record.
func (vm *VM) appliesLoadedInsertDefaults(objectName string) bool {
	if vm.standardInsertDefaultAPI(objectName) != "" {
		return true
	}
	if vm.loadedDefaultsAdminRunAs(objectName) || vm.loadedDefaultsTriggerInsert(objectName) {
		return true
	}
	return objectName == "User" && vm != nil && vm.testContext != nil &&
		vm.testContext.RunAsDepth > 0 && vm.plainDeveloperFieldOrderTest()
}

// loadedDefaultRouteAPIs lists, per object, the source APIs at which the
// routes beyond the plain saved test were captured loading and checking the
// values. Other objects and APIs keep the earlier behavior on those routes.
//
// NATIVE psa-loaded-runas permission_set_loaded_routes/org.tsv:10-11 istest 67.0,68.0
// NATIVE psa-loaded-runas-edges permission_set_loaded_route_edges/org.tsv:7,9 istest 66.0,68.0
// NATIVE psa-loaded-runas-other-admin permission_set_loaded_route_other_admin/org.tsv:2 istest 67.0
// A System.runAs of the test's own user, whether the row was built inside or
// outside the block, and a runAs of another System Administrator both reject
// the insert on the checked fields at 67.0 and 68.0. At 66.0 the same-user
// runAs saves the group.
//
// NATIVE psa-loaded-trigger permission_set_loaded_routes/org.tsv:12-13 istest 62.0,68.0
// NATIVE psa-loaded-trigger-edges permission_set_loaded_route_edges/org.tsv:7-9 istest 66.0,67.0,68.0
// A loaded row that a synchronous trigger body inserts fails on the checked
// fields at 67.0 and 68.0 and saves at 62.0 and 66.0, as user-mode DML does.
//
// NATIVE ptr-runas lookup_product_transfer_loaded/org.tsv:26-27 istest 67.0,68.0
// Two loaded ProductTransfer rows are rejected on the checked fields when
// inserted inside System.runAs of the test user (built before or inside the
// block, in nested runAs blocks and around Test.startTest) and inside runAs
// of another System Administrator. No row covers a ProductTransfer trigger.
var loadedDefaultRouteAPIs = map[materializedDMLObject]apexversion.Range{
	"PermissionSetAssignment": {Since: 67, Until: 69},
	"PermissionSetGroup":      {Since: 67, Until: 69},
	"ProductTransfer":         {Since: 67, Until: 69},
}

// loadedDefaultRunAsOnlyRoutes take the runAs route at any runAs depth and
// not the trigger route.
var loadedDefaultRunAsOnlyRoutes = map[materializedDMLObject]bool{"ProductTransfer": true}

func (vm *VM) loadedDefaultRouteAPI(object string) bool {
	apis, ok := loadedDefaultRouteAPIs[materializedDMLObject(object)]
	return ok && apis.Allows(vm.currentMethod.APIVersion) && vm.loadedDefaultsSingleSourceAPI()
}

// loadedDefaultsAdminRunAs reports a saved test inside one System.runAs of a
// System Administrator with the en_US locale and language, as captured.
func (vm *VM) loadedDefaultsAdminRunAs(object string) bool {
	if vm == nil || vm.testContext == nil || vm.testContext.SeeAllData || vm.testContext.PackageRunAsDepth != 0 ||
		vm.currentClass == "" || !vm.plainDeveloperFieldOrderTest() {
		return false
	}
	if depth := vm.userRunAsDepth(); depth == 0 || depth > 1 && !loadedDefaultRunAsOnlyRoutes[materializedDMLObject(object)] {
		return false
	}
	return vm.loadedDefaultRouteAPI(object)
}

// loadedDefaultsTriggerInsert reports DML in a synchronous trigger body that
// a saved administrator test fired outside runAs.
func (vm *VM) loadedDefaultsTriggerInsert(object string) bool {
	if vm == nil || vm.testContext == nil || vm.testContext.SeeAllData || vm.testContext.Draining ||
		vm.testContext.RunAsDepth != 0 || !vm.currentTrigger || !vm.currentMethod.isTrigger || vm.currentAsyncKind != "" ||
		vm.Org == nil || vm.Org.Namespace != "" || vm.currentMethod.Namespace != "" ||
		!developerFieldDescribeFeatures(vm.Org.Features) ||
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" ||
		!strings.EqualFold(vm.currentUserInfoField("LocaleSidKey", "en_US"), "en_US") ||
		!strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", "en_US"), "en_US") ||
		loadedDefaultRunAsOnlyRoutes[materializedDMLObject(object)] {
		return false
	}
	return vm.loadedDefaultRouteAPI(object)
}

// The captures ran every class and trigger at one source API.
func (vm *VM) loadedDefaultsSingleSourceAPI() bool {
	for _, frame := range vm.callStack {
		if frame.APIVersion != vm.currentMethod.APIVersion {
			return false
		}
	}
	return true
}

func implicitStandardInsertDefault(record Value, objectName, field string) (standardInsertDefault, bool) {
	for _, def := range standardInsertDefaults[materializedDMLObject(objectName)] {
		if field == def.name && isImplicitCapturedInsertDefault(record, field) {
			return def, true
		}
	}
	return standardInsertDefault{}, false
}

// jsonLoadedInsertDefaults are objects whose loaded defaults survive a JSON
// round trip: JSON.deserialize of a serialized loaded record inserts as the
// loaded record does when each checked field still holds its captured value.
//
// NATIVE ptr-provenance lookup_product_transfer_loaded/org.tsv:15-19 istest 60.0,62.0,66.0,67.0,68.0
// PtrBodies.provenance JSON cell: ok at 60.0-66.0 and the
// IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode denial at
// 67.0-68.0, as the clone cell; never INVALID_FIELD_FOR_INSERT_UPDATE.
var jsonLoadedInsertDefaults = map[materializedDMLObject]bool{"ProductTransfer": true}

func (vm *VM) restoreJSONLoadedInsertDefaults(record *Value) {
	if vm == nil || vm.testContext == nil || record == nil || !jsonLoadedInsertDefaults[materializedDMLObject(record.Type)] {
		return
	}
	var fields []string
	for _, def := range standardInsertDefaults[materializedDMLObject(record.Type)] {
		if !def.checkAccess {
			continue
		}
		name, current, exists := objectFieldValue(*record, def.name)
		if !exists || !current.Equal(def.value) {
			return
		}
		fields = append(fields, name)
	}
	for _, name := range fields {
		unmarkExplicitSObjectField(record, name)
		markLoadedSObjectDefaultSource(record, name, String(capturedInsertDefaultSource))
	}
}

// upsertLoadedInsertDefaults are objects whose loaded defaults an upsert
// that creates the record checks as its insert does. Other objects keep the
// merge-base upsert, which no capture covers.
//
// NATIVE ptr-upsert-list lookup_product_transfer_loaded/org.tsv:8-9 istest 67.0,68.0
// NATIVE ptr-upsert-list-low lookup_product_transfer_loaded/org.tsv:2-7 istest 50.0,55.0,60.0,61.0,62.0,66.0
// PtrBodies.statements `upsert f` of a List<ProductTransfer> of new loaded
// rows fails on IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode
// at 67.0-68.0 and saves at 50.0-66.0, as the list insert does.
var upsertLoadedInsertDefaults = map[materializedDMLObject]bool{"ProductTransfer": true}
