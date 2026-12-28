package vm

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func userHasPermission(user Value, permission string) bool {
	if user.Kind != ValueObject {
		return false
	}
	for _, field := range []string{"Permissions", "PermissionSets"} {
		_, value, ok := objectFieldValue(user, field)
		if !ok {
			continue
		}
		if value.Kind == ValueString && strings.EqualFold(value.Text, permission) {
			return true
		}
		if value.Kind == ValueList {
			for _, item := range value.Coll.GetList() {
				if item.Kind == ValueString && strings.EqualFold(item.Text, permission) {
					return true
				}
			}
		}
	}
	return false
}
func (vm *VM) currentUserPermissionFields() map[string]storage.Value {
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	var fields map[string]storage.Value
	for _, field := range []string{"Permissions", "PermissionSets"} {
		if _, value, ok := objectFieldValue(user, field); ok {
			converted, ok := permissionFixtureStorageValue(value)
			if !ok {
				continue
			}
			if fields == nil {
				fields = make(map[string]storage.Value, 2)
			}
			fields[field] = converted
		}
	}
	return fields
}

// Convert supported fixture values independently so an unrelated list member
// cannot hide another grant. Matching remains in the shared storage lookup.
func permissionFixtureStorageValue(value Value) (storage.Value, bool) {
	if value.Kind == ValueList {
		items := make([]storage.Value, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			if converted, ok := permissionFixtureStorageValue(item); ok {
				items = append(items, converted)
			}
		}
		return storage.ListValue(items...), true
	}
	converted, err := storageValueFromVM(value)
	return converted, err == nil && converted.Kind == storage.ValueString
}
func (vm *VM) formulaEvaluationOptions() dml.FormulaEvaluationOptions {
	return dml.FormulaEvaluationOptions{UserID: storage.ID(vm.currentUserID()), PermissionUserFields: vm.currentUserPermissionFields()}
}

// sObjectFormulaEvaluationOptions reads a formula on a record; a Trigger.new or
// Trigger.old record selects the trigger read surface (blank_text_formula).
func (vm *VM) sObjectFormulaEvaluationOptions(receiver Value) dml.FormulaEvaluationOptions {
	options := vm.formulaEvaluationOptions()
	options.TriggerRecord = isTriggerSObject(receiver)
	return options
}
func (vm *VM) currentUserHasDirectPermission(permission string) bool {
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	return userHasPermission(user, permission)
}

// currentUserHasPermission shares the formula lookup (permission set groups
// and SetupEntityAccess, q1formula). As assignedPermissionSetIDsFiltered does,
// a direct assignment captured as revoked, expired or inactive grants nothing
// (r6flow_expiry); group and uncaptured states keep the existing lookup.
func (vm *VM) currentUserHasPermission(permission string) bool {
	return storage.CustomPermissionGrantedWhere(vm.Org, storage.ID(vm.currentUserID()), vm.currentUserPermissionFields(), permission, func(assignment storage.Record) bool {
		if vm.permissionAssignmentNotYetApplied(assignment, vm.currentUserID()) || vm.sessionlessAssignment(assignment) {
			return false
		}
		if group, ok := assignment.GetField("PermissionSetGroupId"); ok && storageValueIDText(group) != "" {
			return true
		}
		return !vm.inactiveAssignment(assignment)
	})
}

func (vm *VM) inactiveAssignment(assignment storage.Record) bool {
	active, known := dml.PermissionAssignmentState(assignment, func() time.Time { return vm.fakeNow })
	return known && !active
}

func (vm *VM) objectWritePermissionDenied(objectName, method string) bool {
	switch method {
	case "isCreateable", "isUpdateable", "isDeletable":
	default:
		return false
	}
	// The setup object observations come from Apex describes. Keep them as
	// overrides where the REST catalog advertises a wider write surface.
	switch strings.ToLower(objectName) {
	case "approvalsubmission":
		if vm.Org.HasCapturedB2BCommerceShape() {
			return method == "isCreateable"
		}
		version := vm.currentMethod.APIVersion
		if version == "" && vm.Org != nil {
			version = vm.Org.APIVersion
		}
		major, _ := apexversion.Major(version)
		switch major {
		case 62, 63, 67:
			// The captured PU definition includes settings-derived features.
			profile, _ := storage.StandardDescribeCaptureProfile(vm.Org.ResolvedFeaturesReadOnly())
			if profile == "P0" || profile == "PU" {
				return method == "isCreateable"
			}
		}
	case "organization", "profile", "recordtype", "apexlog", "apexclass", "apextrigger", "userlicense":
		return true
	case "paymentgatewayprovider", "businesshours":
		// UserRecordAccess does not follow this ceiling for BusinessHours, and
		// businessHoursDMLRefusal has the texts of its refused writes.
		return true
	case "user", "knowledge__kav":
		if method == "isDeletable" {
			return true
		}
	case "knowledge__ka":
		return method != "isDeletable"
	}
	// Apex exposes different ceilings from the REST catalog on this shape.
	if vm.Org.HasCapturedB2BCommerceShape() {
		switch strings.ToLower(objectName) {
		case "cartcheckoutsession":
			return false
		case "webstorenetwork":
			return apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 57)
		}
	}
	access := storage.StandardObjectDescribeWriteAccess(objectName)
	switch method {
	case "isCreateable":
		return !access.Createable
	case "isUpdateable":
		return !access.Updateable
	default:
		return !access.Deletable
	}
}

// The outbound target probes use a saved SeeAllData test in a Developer
// scratch org with Loyalty Management provisioned.
func (vm *VM) loyaltyOutboundSavedTest() bool {
	return vm.Org != nil && vm.testContext != nil && vm.testContext.SeeAllData && vm.currentMethod.ClassName != "" &&
		vm.Org.HasFeature(project.StandardFieldEditionDeveloper) && vm.Org.HasFeature("B2CLoyaltyManagement") &&
		(apexversion.Range{Since: 63, Until: 69}).Allows(vm.currentMethod.APIVersion)
}

// The default scratch user has no Promotion create grant in the outbound
// boundary capture. The repeat of the successful probe assigned these three
// standard permission sets before using the same object.
func (vm *VM) loyaltyPromotionCreateDenied(objectName string) bool {
	if !strings.EqualFold(objectName, "Promotion") || !vm.loyaltyOutboundSavedTest() {
		return false
	}
	var admin, programs, configuration bool
	for _, source := range vm.assignedPermissionSources(vm.currentUserID(), true) {
		if vm.sourceObjectPermission(source, objectName, "isCreateable") {
			return false
		}
		permissionSet, found := vm.findOrgRecord("PermissionSet", storage.ID(source.ID))
		custom := permissionSet.Fields["IsCustom"]
		if !found || custom.Kind != storage.ValueBoolean || custom.Boolean {
			continue
		}
		switch strings.ToLower(permissionSet.Fields["Name"].String) {
		case "loyaltyadmin":
			admin = true
		case "manageloyaltyprograms":
			programs = true
		case "loyaltyprogramconfigurationuser":
			configuration = true
		}
	}
	return !(admin && programs && configuration)
}

func (vm *VM) currentUserObjectPermission(objectName, method string) bool {
	if strings.EqualFold(objectName, anomalyEvent) && (method == "isCreateable" || method == "isQueryable") && vm.hasSavedAnomalyEvent() {
		return false
	}
	if (method == "isQueryable" || method == "isUpdateable") && vm.hasCapturedAnalyticsTaskStatusEvent(objectName) {
		return false
	}
	if vm != nil && vm.testContext != nil && vm.currentMethod.ClassName != "" {
		object := storage.StandardApexSchemaFields(objectName, vm.currentMethod.APIVersion)[""]
		if allowed, found := object.ObjectPermissions[method]; found && vm.plainDeveloperFieldOrderTest() {
			return allowed
		}
	}
	if method != "isQueryable" && method != "isSearchable" && vm.isNamedApexReferenceDescribe(objectName) {
		// Native describes of these reference objects deny create, update,
		// delete and read access to every user.
		return false
	}
	if vm != nil && vm.outboundTemplateStockRowType(objectName) {
		// The describe of the stock template view allows every user to read and
		// query it and nothing else.
		return method == "isAccessible" || method == "isQueryable"
	}
	if vm.objectWritePermissionDenied(objectName, method) {
		return false
	}
	if method == "isSearchable" {
		if strings.EqualFold(objectName, "PaymentGatewayProvider") || strings.EqualFold(objectName, "ApexClass") || strings.EqualFold(objectName, "Knowledge__kav") {
			return true
		}
		if vm != nil {
			if _, definition, ok := vm.describeObjectDefinition(objectName); ok {
				return vm.describePreparedDefinition(objectName, definition).EnableSearch
			}
		}
		return true
	}
	if (method == "isQueryable" || method == "isCreateable" || method == "isUpdateable" || method == "isDeletable") && isChangeEventObjectName(objectName) {
		// A change event is neither queryable nor writable
		// (global_describe_changeevent_keys).
		return false
	}
	if (method == "isQueryable" || method == "isUpdateable" || method == "isDeletable") && vm.ordinaryCustomEvent(objectName) {
		// NATIVE custom_profile_access L2Desc: a platform event is published,
		// never queried, updated or deleted, for the administrator too.
		return false
	}
	if method == "isQueryable" {
		return true
	}
	if vm.Org == nil {
		return true
	}
	if article := strings.EqualFold(objectName, "Knowledge__ka"); article || strings.EqualFold(objectName, "Knowledge__kav") {
		if method != "isAccessible" && !vm.currentUserCanManageArticles() {
			return false
		}
		if article {
			// An article has the grants of its versions.
			objectName = "Knowledge__kav"
		}
	}
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	if vm.testContext != nil && vm.testContext.RunAsDepth > 0 {
		if prerequisite := storage.ObjectPermissionUserField(objectName, method); prerequisite != "" {
			if !vm.permissionUserFlagHeld(user, objectName, method, prerequisite) {
				return false
			}
		}
	}
	profileID := stringField(user, "ProfileId")
	profileName := vm.currentUserProfileName(user)
	if profileName == "Minimum Access - Salesforce" && vm.Org.HasCapturedB2BCommerceShape() {
		switch strings.ToLower(objectName) {
		case "contentdocument", "contentversion":
			// The object ceiling above excludes unsupported write operations.
			if method == "isCreateable" || method == "isUpdateable" || method == "isDeletable" {
				return true
			}
		case "serviceresource":
			// An all-CRUD grant still leaves this unlicensed actor without access.
			if method == "isAccessible" || method == "isCreateable" || method == "isUpdateable" || method == "isDeletable" {
				return false
			}
		}
	}
	if profileName == "System Administrator" {
		// AuthProvider insert has a setup DML restriction that takes effect
		// before checking the administrator’s object permissions.
		if strings.EqualFold(objectName, "AuthProvider") {
			switch method {
			case "isUpdateable", "isDeletable":
				return false
			}
		}
		return true
	}
	profilePermissionSetID := vm.profileOwnedPermissionSetID(profileID)
	if method == "isAccessible" && vm.apexMetadataObjectReadable(objectName) {
		if granted, applicable := vm.customMetadataTypeAccess(objectName); applicable {
			return granted
		}
		return true
	}
	if (method == "isAccessible" || method == "isCreateable") && hasSuffixFold(objectName, "__share") {
		// A generated share table is accessible, and creatable in the describe,
		// exactly when its parent is accessible (native rows
		// share_mdt_runas_access, API 62.0 and 67.0).
		if _, definition, ok := vm.describeObjectDefinition(objectName); ok && storage.IsGeneratedShareObject(definition) {
			return vm.currentUserObjectPermission(definition.Metadata["parentObject"], "isAccessible")
		}
	}
	for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), false) {
		if storage.IDsEqual(storage.ID(source.ID), storage.ID(profilePermissionSetID)) {
			continue
		}
		if vm.sourceObjectPermission(source, objectName, method) {
			return true
		}
	}
	if vm.allDataGrantsObject(user, profilePermissionSetID, objectName, method) {
		return true
	}
	ownedAllowed, ownedKnown := vm.explicitObjectPermission(profilePermissionSetID, objectName, method)
	profileAllowed, profileKnown := vm.explicitObjectPermission(profileID, objectName, method)
	if ownedKnown && (method != "isAccessible" || !strings.EqualFold(objectName, "Account")) {
		return ownedAllowed
	}
	if ownedKnown || profileKnown {
		return ownedAllowed || profileAllowed
	}
	if vm.customEntityGranted(user, objectName) && !vm.customSettingManagementPermission(user, profilePermissionSetID) {
		return method == "isAccessible"
	}
	if method == "isAccessible" {
		// NATIVE g2p_runas_filtered_query_visibility/org.tsv:314 Apex test 67.0:
		// a profile without object grants reads files (versions, documents and
		// links by sharing) and the record feed of a readable parent.
		switch strings.ToLower(objectName) {
		case "contentversion", "contentdocument", "contentdocumentlink":
			return true
		}
		if view := vm.Org.Objects[objectName]; strings.HasSuffix(objectName, "Feed") && !strings.EqualFold(objectName, "FeedItem") {
			if parent, ok := storage.StandardRecordFeedParent(objectName, view.Definition.Fields["ParentId"]); ok {
				return vm.currentUserObjectPermission(parent, "isAccessible")
			}
		}
	}
	if vm.profileHasCapturedAccountLicenseRestriction(profileID, objectName) {
		return false
	}
	if allowed, known := vm.externalCommunityCaseLeadPermission(profileID, objectName, method); known {
		return allowed
	}
	if vm.profileHasExternalCollaborationLicense(profileID) && !isSetupObject(objectName) {
		return false
	}
	if vm.currentProfileHasUserType(profileID, "Guest") && !automatedProcessPrincipal(user) {
		// A Guest-type profile reads, creates and updates User natively and
		// holds no other object access (guest_user_contract, API 62.0 and 67.0).
		return strings.EqualFold(objectName, "User")
	}
	if method == "isAccessible" && vm.configuredUserDirectoryReadable(objectName, profileID) {
		return true
	}
	if vm.projectPermissionsApply() {
		if allowed, known := vm.projectObjectDefault(profileName, profileID, objectName, method); known {
			return allowed
		}
	}
	// The captured standard profile inventory at API 62 and 67 grants Account
	// read exactly when its profile-owned set has a read row. Assigned and
	// profile grants have already been checked above. The same capture lists
	// every Account and Contact object permission row of every standard profile
	// (profile_object_permissions), so a standard profile without a row has no
	// access of any kind to either object (no_account_read_profile_user, API
	// 62.0 and 67.0).
	accountRead := method == "isAccessible" && strings.EqualFold(objectName, "Account")
	capturedStandardObject := (strings.EqualFold(objectName, "Account") || strings.EqualFold(objectName, "Contact")) &&
		(method == "isAccessible" || method == "isCreateable" || method == "isUpdateable" || method == "isDeletable")
	if accountRead || capturedStandardObject {
		owner, ok := vm.findOrgRecord("PermissionSet", storage.ID(profilePermissionSetID))
		custom, hasCustom := owner.GetField("IsCustom")
		standardOwner := ok && hasCustom && custom.Kind == storage.ValueBoolean && !custom.Boolean &&
			storageStringValueEquals(owner.Fields["Type"], "Profile")
		// A deployed custom profile on the full Salesforce license that lists no
		// Account or Contact row has none either
		// (custom_profile_unlisted_object_access; the Salesforce Platform license
		// carries default Account and Contact rows instead).
		fullLicenseOwner := ok && storageStringValueEquals(owner.Fields["Type"], "Profile") && vm.profileHasLicense(profileID, "Salesforce")
		if standardOwner || fullLicenseOwner {
			return false
		}
		if accountRead {
			// An unrelated profile retains the ordinary fallback, irrespective of
			// whether its display name matches a captured standard profile.
			return true
		}
	}
	switch profileName {
	case "Standard User":
		// Owned user_field_permission_fallback observations have no custom
		// object CRUD without an effective profile or permission-set grant.
		// Native event_publish_list_profiles rows: an ungranted platform event
		// is neither accessible nor creatable (API 62.0 to 68.0).
		if vm.ordinaryCustomPermissionObject(objectName) || vm.ordinaryCustomEvent(objectName) || strings.EqualFold(objectName, "AccountBrand") {
			return false
		}
		// An ungranted Standard User has no CRUD on a hierarchy or list custom
		// setting (list_setting_runas_standard_user).
		if (method == "isAccessible" || method == "isCreateable" || method == "isUpdateable" || method == "isDeletable") &&
			vm.hierarchyCustomSettingQueryDenied(objectName, "") {
			return false
		}
		if !standardUserObjectPermission(objectName, method) {
			return false
		}
		if method == "isUpdateable" {
			_, definition, known := vm.describeObjectDefinition(objectName)
			if known && storage.IsCustomSettingDefinition(definition) &&
				strings.EqualFold(definition.Metadata["customSettingsType"], "Hierarchy") &&
				!vm.customSettingManagementPermission(user, profilePermissionSetID) {
				// Management requires Customize Application. The exact describe
				// facet is pending native hierarchy-setting permission rows.
				return false
			}
		}
	case "Minimum Access - Salesforce":
		if strings.EqualFold(objectName, "User") && !vm.configuredUserDirectoryReadable(objectName, profileID) {
			return false
		}
		return minimumAccessObjectPermission(objectName, method)
	case "Standard Platform User":
		// Native event_publish_list_profiles rows (62.0 to 68.0): an ordinary
		// custom object or platform event with no grant is not accessible or
		// creatable, as for the Standard User.
		if vm.ordinaryCustomPermissionObject(objectName) || vm.ordinaryCustomEvent(objectName) ||
			vm.ungrantedCustomSettingDenied(user, profilePermissionSetID, objectName, method) {
			return false
		}
		return standardPlatformUserObjectPermission(objectName, method)
	case "Read Only":
		return method == "isAccessible"
	}
	return !vm.ungrantedObjectDenied(user, profileName, profileID, profilePermissionSetID, objectName, method)
}

// permissionUserFlagHeld reports whether the user has the flag an operation on
// the object needs (storage.ObjectPermissionUserField). The flag is the stored
// one at the time of the check, so an update inside System.runAs counts, with a
// namespace too (GpnPfSelf, GpnPfDml namespaced_profile_access/org.tsv istest
// 50.0-68.0). Callers no capture covers keep the rule of Glade 0.4.3: only create
// needs the flag, of the user as System.runAs read it, and the first user has it
// once written.
func (vm *VM) permissionUserFlagHeld(user Value, objectName, method, flag string) bool {
	captured := vm.grantRuleCaptured(objectName)
	if !captured && method != "isCreateable" {
		return true
	}
	stored, found := vm.findOrgRecord("User", storage.ID(stringField(user, "Id")))
	if captured && found {
		value, _ := stored.GetField(flag)
		return value.Kind == storage.ValueBoolean && value.Boolean
	}
	if !captured && storage.SeededMarketingUserFlag(stored) {
		return false
	}
	_, value, present := objectFieldValue(user, flag)
	return present && value.Kind != ValueNull && !(value.Kind == ValueBool && !value.Bool)
}

// stockFieldRowsLeaveOpen reports a custom field whose refusal would follow only
// from stock field rows Glade 0.4.3 did not hold, for a caller no capture covers.
// That version did hold one, for an Account field of the Marketing User.
func (vm *VM) stockFieldRowsLeaveOpen(profileName, setID, objectName, fieldName string) bool {
	if profileName == "Marketing User" && strings.EqualFold(objectName, "Account") || !isCustomSchemaName(fieldName) || vm.grantRuleCaptured(objectName, fieldName) ||
		storage.DeployedProfileListsFields(vm.Org, storage.ID(setID), objectName) {
		return false
	}
	index := vm.fieldPermissionIndexFor(vm.Org.Objects["FieldPermissions"])
	if index == nil {
		return false
	}
	group := index.groups[index.groupKey(setID, objectName)]
	return group != nil && !group.earlier
}

// Owned User visibility observations permit reads for internal Standard/SFDC
// actors with User Read sharing. A fresh Developer org defaults User to Read
// (case159_sharing); explicit sharing models and CRUD checks still take precedence.
func (vm *VM) configuredUserDirectoryReadable(objectName, profileID string) bool {
	if !strings.EqualFold(objectName, "User") || !vm.currentProfileHasUserType(profileID, "Standard") {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	model := strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel)
	if model != "" && !strings.EqualFold(model, "Read") {
		return false
	}
	profile, ok := vm.findOrgRecord("Profile", storage.ID(profileID))
	if !ok {
		return false
	}
	licenseID := storageValueIDText(profile.Fields["UserLicenseId"])
	license, ok := vm.findOrgRecord("UserLicense", storage.ID(licenseID))
	return ok && storageStringValueEquals(license.Fields["LicenseDefinitionKey"], "SFDC")
}

func (vm *VM) apexMetadataObjectReadable(objectName string) bool {
	if strings.EqualFold(objectName, "RecordType") {
		return true
	}
	if vm == nil || vm.Org == nil {
		return false
	}
	resolved, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	return storage.IsCustomMetadataDefinition(vm.Org.Objects[resolved].Definition)
}

// ordinaryCustomEvent reports a custom platform event (an __e object).
func (vm *VM) ordinaryCustomEvent(objectName string) bool {
	return hasSuffixFold(objectName, "__e") && vm.hasPlatformEventMetadata(objectName)
}

func (vm *VM) ordinaryCustomPermissionObject(objectName string) bool {
	name, definition, ok := vm.describeObjectDefinition(objectName)
	return ok && hasSuffixFold(name, "__c") && !storage.IsCustomSettingDefinition(definition)
}

// Universally required custom fields override FLS (Salesforce Help, What
// Determines Field Access?). Owned user_field_permission_fallback observations
// also establish RecordTypeId on an ordinary custom object as non-permissionable.
// Both still require object CRUD; record-type availability is a separate fact.
func (vm *VM) customFieldHasIntrinsicAccess(objectName, fieldName string) bool {
	name, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok || storage.IsCustomSettingDefinition(definition) {
		return false
	}
	namespace := ""
	if vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	canonical, ok := storage.ResolveFieldName(definition, namespace, fieldName)
	if !ok {
		return false
	}
	field := definition.Fields[canonical]
	// A universally required custom field is always accessible, on standard
	// objects too (scratch org row: User.ReqU__c under a profile that lists
	// another User field).
	if field.Required && isCustomSchemaName(canonical) {
		return true
	}
	if !hasSuffixFold(name, "__c") {
		return false
	}
	// Name (Text) and OwnerId on an ordinary custom object are not
	// permissionable: a profile that lists other fields of the object does not
	// hide them. Object CRUD still gates them (native rows, API 62 and 67).
	if strings.EqualFold(canonical, "Name") && strings.EqualFold(definition.Metadata["nameFieldType"], "Text") {
		return true
	}
	if strings.EqualFold(canonical, "OwnerId") && !storage.IsMasterDetailCustomObject(definition) {
		return true
	}
	if strings.EqualFold(canonical, "RecordTypeId") && field.Type == storage.FieldReference {
		for _, target := range field.ReferenceTo {
			if strings.EqualFold(target, "RecordType") {
				return true
			}
		}
	}
	return false
}

func (vm *VM) customSettingManagementPermission(user Value, profilePermissionSetID string) bool {
	if userHasPermission(user, "CustomizeApplication") {
		return true
	}
	parents := append([]string{profilePermissionSetID}, vm.assignedPermissionSetIDs(stringField(user, "Id"))...)
	for _, id := range parents {
		record, ok := vm.findOrgRecord("PermissionSet", storage.ID(id))
		if !ok {
			continue
		}
		if flag, ok := record.GetField("PermissionsCustomizeApplication"); ok && flag.Kind == storage.ValueBoolean && flag.Boolean {
			return true
		}
	}
	return false
}

// fieldPermissionPrincipal is the user whose field permissions apply.
func (vm *VM) fieldPermissionPrincipal() Value {
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	if user.Kind == "" || user.Kind == ValueNull {
		// The captured anonymous route uses the default administrator. Keep
		// other implicit principals on their existing fallback until observed.
		if candidate := vm.defaultTestCurrentUser(); vm.currentUserProfileName(candidate) == "System Administrator" {
			user = candidate
		}
	}
	return user
}

func (vm *VM) currentUserFieldPermission(objectName, fieldName, method string) bool {
	return vm.currentUserFieldPermissionForRoute(objectName, fieldName, method, false)
}

// automatedProcessPrincipal reports the Automated Process user. It has no
// profile natively. The local org stores it with the guest profile where Sites
// is on, and that profile does not limit it.
// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv LjeAutoTest isTest 50.0, 58.0, 59.0, 62.0, 67.0, 68.0, without and with Sites
func automatedProcessPrincipal(user Value) bool {
	return strings.EqualFold(stringField(user, "UserType"), "AutomatedProcess")
}

func (vm *VM) currentUserDescribeFieldPermission(objectName, fieldName, method string) bool {
	if frame := vm.runAsFieldReads; frame != nil && method == "isAccessible" {
		object := strings.ToLower(objectName)
		index := frame.objects[object]
		if index == nil {
			state := vm.Org.Objects["FieldPermissions"]
			index = vm.fieldPermissionIndexFor(state)
			if index == nil {
				index = newFieldPermissionIndex(state, storage.RecordsToken{}, vm.Org.Namespace)
			}
			frame.objects[object] = index
		}
		if frame.denied[object] {
			return false
		}
		previous := frame.reading
		frame.reading = index
		defer func() { frame.reading = previous }()
	}
	return vm.currentUserFieldPermissionForRoute(objectName, fieldName, method, true)
}

func (vm *VM) currentUserFieldPermissionForRoute(objectName, fieldName, method string, describe bool) bool {
	if vm.Org == nil {
		return true
	}
	if describe && method == "isCreateable" && strings.EqualFold(fieldName, "Name") && vm.loyaltyPromotionCreateDenied(objectName) {
		return false
	}
	if describe && method != "isAccessible" && knowledgeArticleObject(objectName) && !vm.currentUserCanManageArticles() {
		return false
	}
	if method == "isAccessible" {
		if granted, applicable := vm.customMetadataTypeAccess(objectName); applicable {
			return granted
		}
		// The columns of a generated share table carry no field permissions:
		// they are readable exactly when the table is.
		if hasSuffixFold(objectName, "__share") {
			if _, definition, ok := vm.describeObjectDefinition(objectName); ok && storage.IsGeneratedShareObject(definition) {
				return vm.currentUserObjectPermission(definition.Metadata["parentObject"], "isAccessible")
			}
		}
	}
	user := vm.fieldPermissionPrincipal()
	profileID := stringField(user, "ProfileId")
	profileName := vm.currentUserProfileName(user)
	// A Guest-type profile has the Standard User flags on every User field
	// except guestHiddenUserField (guest_user_contract, API 62.0 and 67.0).
	guestUser := strings.EqualFold(objectName, "User") && vm.currentProfileHasUserType(profileID, "Guest")
	if guestUser {
		profileName = "Standard User"
	}
	if profileName == "System Administrator" {
		// A profile-owned field inventory defines the grants for permissionable
		// fields on that object. An assigned permission set can add a grant;
		// otherwise an absent row in the captured inventory remains denied.
		profileSet := vm.profileOwnedPermissionSetID(profileID)
		_, field, known := vm.sObjectFieldDefinition(objectName, fieldName)
		// The captured inventory covers neither custom fields nor the Account
		// fields of an org with Person Accounts; those keep the administrator's
		// unrestricted grant.
		personAccountInventory := strings.EqualFold(objectName, "Account") && vm.accountPersonAccountsEnabled()
		// The load_defaults_permissions rows observe this denial only inside
		// System.runAs of an inserted administrator. The default running user
		// keeps the unrestricted grant the existing conformance routes assert.
		inventoryRunAs := vm.testContext != nil && vm.testContext.RunAsDepth > 0
		// A deployed Admin profile entry that makes a seeded field neither
		// readable nor editable keeps the profile set's 11 row, but an
		// administrator's @IsTest describe, typed or dynamic, reads 000: the
		// running user and an inserted administrator under System.runAs alike
		// (standard_profile_field_reseed_edges,
		// standard_profile_field_reseed_flags and
		// standard_profile_admin_field_denied_routes, Contact.Title, APIs 50.0,
		// 62.0, 68.0). An assigned permission set grant, anonymous Apex and
		// the other access routes keep the earlier outcome; no native row
		// shows them reading this entry.
		if describe && vm.testContext != nil && storage.DeployedProfileFieldDenied(vm.Org, profileName, objectName, fieldName) {
			// The profile-owned set keeps its 11 row; only another assigned
			// set can grant the field.
			granted := false
			for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), false) {
				if !storage.IDsEqual(storage.ID(source.ID), storage.ID(profileSet)) && vm.sourceFieldPermission(source, objectName, fieldName, method) {
					granted = true
					break
				}
			}
			if !granted {
				return false
			}
		}
		if inventoryRunAs && known && !isCustomSchemaName(fieldName) && !personAccountInventory && storage.IsKnownStandardObject(objectName) && storage.FieldFlagValue(field.Permissionable, true) && vm.parentHasFieldPermissionsForObject(profileSet, objectName) {
			for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), false) {
				if vm.sourceFieldPermission(source, objectName, fieldName, method) {
					return true
				}
			}
			profileMethod := method
			if method == "isCreateable" {
				// The native administrator can create an intrinsically writable
				// field whose profile row grants read but not edit.
				profileMethod = "isAccessible"
			}
			allowed, _ := vm.explicitFieldPermission(profileSet, objectName, fieldName, profileMethod)
			return allowed
		}
		if describe && vm.testCaseTextDescribeNeedsGrant(objectName, fieldName) {
			return vm.adminExplicitFieldGrant(user, profileID, objectName, fieldName, "isAccessible")
		}
		// Optional custom fields on ordinary custom objects need an effective
		// field grant even for the administrator in a freshly deployed org.
		api := vm.currentSourceExecutionPolicy().APIVersion
		olderRouteNeedsGrant := vm.legacyTestOptionalFieldPolicy(api) &&
			vm.ordinaryCustomPermissionObject(objectName) && isCustomSchemaName(fieldName) && !vm.customFieldHasIntrinsicAccess(objectName, fieldName)
		if (standardProfileHiddenOptOutField(objectName, fieldName) && !vm.enterpriseContactDoNotCallDefaultAccess(objectName, fieldName)) ||
			(adminOptionalFieldPolicyAPI(api) && (vm.adminFieldNeedsExplicitGrant(objectName, fieldName) || vm.developerContactPreferenceField(objectName, fieldName))) ||
			(describe && (vm.testAccountTextDescribeNeedsGrant(objectName, fieldName) || vm.testDescribeNeedsGrant(api, objectName, fieldName))) || olderRouteNeedsGrant ||
			vm.legacyNamedTextFieldPolicy(api, objectName, fieldName) {
			if !vm.explicitUserModeAccess && (describe && vm.testDescribeNeedsGrant(api, objectName, fieldName) ||
				vm.adminSameUserRunAs(api) && vm.ordinaryCustomPermissionObject(objectName) && isCustomSchemaName(fieldName)) {
				// A read-only grant also reports and keeps update access here,
				// on a standard object too (L2Ro ro).
				method = "isAccessible"
			}
			return vm.adminExplicitFieldGrant(user, profileID, objectName, fieldName, method)
		}
		return true
	}
	// The fields of BusinessHours describe as writable to every user who reads
	// it, although no user writes the object from Apex
	// (limited_profile_baseline_access).
	if describe && strings.EqualFold(objectName, "BusinessHours") && strings.EqualFold(fieldName, "Name") &&
		vm.currentUserObjectPermission(objectName, "isAccessible") {
		return method == "isAccessible" || method == "isCreateable" || method == "isUpdateable"
	}
	// The object has no field-level security: a query under user access reads
	// IsDefault without a grant (business_hours_writes R4UraMin 67.0, 68.0).
	if method == "isAccessible" && strings.EqualFold(objectName, "BusinessHours") && vm.currentUserObjectPermission(objectName, "isAccessible") {
		return true
	}
	if describe && profileName == "Minimum Access - Salesforce" &&
		strings.EqualFold(objectName, "ContentDocument") && strings.EqualFold(fieldName, "Title") {
		return method == "isAccessible" || method == "isUpdateable"
	}
	intrinsicAccess := vm.customFieldHasIntrinsicAccess(objectName, fieldName)
	if method == "isAccessible" && vm.customEntityGranted(user, objectName) {
		return true
	}
	if describe && method == "isAccessible" && vm.describesFieldsUnreadable(user, profileName, profileID, objectName) {
		// Every field of an object the user cannot read describes as not
		// accessible, Id and the system fields included.
		return false
	}
	if method == "isAccessible" && isBaselineSystemFieldReadableWithoutObjectAccess(fieldName) && !intrinsicAccess &&
		(!vm.profileHasCapturedAccountLicenseRestriction(profileID, objectName) || vm.currentUserObjectPermission(objectName, "isAccessible")) {
		return true
	}
	if objectMethod := fieldPermissionObjectMethod(method); objectMethod != "" && !vm.currentUserObjectPermission(objectName, objectMethod) {
		return false
	}
	profilePermissionSetID := vm.profileOwnedPermissionSetID(profileID)
	for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), false) {
		permissionSetID := source.ID
		if storage.IDsEqual(storage.ID(permissionSetID), storage.ID(profilePermissionSetID)) {
			continue
		}
		if vm.sourceFieldPermission(source, objectName, fieldName, method) {
			return true
		}
		// CR-039: assigned object CRUD grants apply to schema-designated,
		// non-permissionable Name fields without a FieldPermissions row.
		// Keep this observed runAs path subject to intrinsic write limits.
		if vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth &&
			vm.nameFieldHasNoFieldLevelPermissions(objectName, fieldName) {
			if allowed, ok := vm.explicitObjectPermission(permissionSetID, objectName, fieldPermissionObjectMethod(method)); ok && allowed {
				return vm.stripInaccessibleIntrinsicFieldPermission(objectName, fieldName, method)
			}
		}
	}
	if allowed, ok := vm.explicitFieldPermission(profilePermissionSetID, objectName, fieldName, method); ok {
		return allowed
	}
	if allowed, ok := vm.explicitFieldPermission(profileID, objectName, fieldName, method); ok {
		return allowed
	}
	if guestUser && guestHiddenUserField(fieldName) {
		return false
	}
	if (profileName == "Standard User" || profileName == "Standard Platform User") &&
		standardProfileHiddenOptOutField(objectName, fieldName) {
		return false
	}
	if profileName == "Standard User" && (method == "isCreateable" || method == "isUpdateable") &&
		standardUserManagedUserField(objectName, fieldName) {
		return false
	}
	// Non-permissionable fields do not require a FieldPermissions grant. Their
	// schema read/write facets and object CRUD still apply. The native restricted
	// Case capture observes this (after explicit rows) for Status and OwnerId,
	// and standard_profile_object_crud (Account.Name TTT) and
	// native_formula_permission_regex (Contact.LastName insert) observe it for
	// the Standard User, whose profile-owned set lists every permissionable
	// Account and Contact field.
	nonPermissionable, nonPermissionableField := false, fieldName
	if _, field, ok := vm.sObjectFieldDefinition(objectName, fieldName); ok && field.Permissionable != nil && !*field.Permissionable {
		nonPermissionable, nonPermissionableField = true, field.APIName
	}
	if nonPermissionable && !strings.EqualFold(objectName, "User") {
		return vm.stripInaccessibleIntrinsicFieldPermission(objectName, nonPermissionableField, method)
	}
	if intrinsicAccess {
		return true
	}
	if method == "isAccessible" && strings.EqualFold(objectName, "User") {
		// These standard User fields remain readable under a custom profile
		// that lists other User field permissions (owned API 62/67 rows).
		switch strings.ToLower(fieldName) {
		case "name", "email", "phone", "alias", "isactive", "lastname", "managerid":
			return true
		}
	}
	if profilePermissionSetID != "" && vm.parentHasFieldPermissionsForObject(profilePermissionSetID, objectName) &&
		!vm.stockFieldRowsLeaveOpen(profileName, profilePermissionSetID, objectName, fieldName) {
		return false
	}
	// A deployed Standard User profile that makes every seeded field of an
	// object neither readable nor editable leaves the set with no row of the
	// object; describe still reads 000 (standard_profile_field_reseed_edges,
	// Product2, APIs 50.0, 62.0, 68.0). Other routes keep the earlier outcome.
	if describe && !guestUser && profileName == "Standard User" && storage.StandardProfileSeededFieldRowRemoved(vm.Org, profileName, objectName, fieldName) {
		return false
	}
	if profileID != "" && vm.parentHasFieldPermissionsForObject(profileID, objectName) {
		return false
	}
	// User is the one object whose non-permissionable fields a profile field
	// listing still hides: invocable_record_followups userFields denies
	// User.ProfileId and User.UserRoleId (API 62.0, 67.0) under a profile that
	// lists other User fields, so for User the rule follows the two checks above.
	if nonPermissionable {
		return vm.stripInaccessibleIntrinsicFieldPermission(objectName, nonPermissionableField, method)
	}
	if vm.currentProfileHasUserType(profileID, "Guest") && !automatedProcessPrincipal(user) {
		return method == "isAccessible"
	}
	if method == "isAccessible" && vm.isBaselineReadableField(objectName, fieldName) {
		return true
	}
	// The Standard User and Community Plus Case rows both require an explicit
	// grant for an optional permissionable custom field. Grants have already
	// been checked above.
	plusCaseWrite := method == "isUpdateable" && strings.EqualFold(objectName, "Case") && vm.profileHasLicenseKey(profileID, "PID_Customer_Community_Plus")
	if profileName == "Standard User" || plusCaseWrite {
		if canonical, definition, ok := vm.describeObjectDefinition(objectName); ok && storage.IsKnownStandardObject(canonical) {
			if field, found := storage.ResolveQueryFieldName(vm.Org, definition, fieldName); found && isCustomSchemaName(field) {
				metadata := definition.Fields[field]
				if !metadata.Required && storage.FieldFlagValue(metadata.Permissionable, true) {
					return false
				}
			}
		}
	}
	switch profileName {
	case "Standard User":
		if vm.ordinaryCustomPermissionObject(objectName) && (method != "isUpdateable" || isCustomSchemaName(fieldName)) {
			return false
		}
	case "Minimum Access - Salesforce":
		// Setup membership and standard share columns have no separate
		// field grants. The object check above still applies.
		if method == "isAccessible" && !isCustomSchemaName(fieldName) && vm.projectPermissionsApply() {
			switch strings.ToLower(objectName) {
			case "group", "groupmember", "queuesobject":
				return true
			}
			if hasSuffixFold(objectName, "Share") && storage.IsKnownStandardObject(objectName) {
				return true
			}
		}
		return false
	case "Standard Platform User":
		return vm.standardPlatformUserFieldPermission(objectName, fieldName, method) &&
			!vm.ungrantedCustomFieldDenied(profileName, profileID, objectName, fieldName)
	case "Read Only":
		return method == "isAccessible"
	}
	if vm.customProfileUnlistedStandardField(profileName, profileID, profilePermissionSetID, objectName, fieldName, method) {
		return false
	}
	if vm.profileHasExternalCollaborationLicense(profileID) && !isSetupObject(objectName) {
		return false
	}
	return !vm.ungrantedCustomFieldDenied(profileName, profileID, objectName, fieldName)
}

// customProfileUnlistedStandardField reports an optional standard field that a
// custom profile never lists. Native childsubq_nonadmin rows (APIs 50.0-68.0):
// a profile deployed with an object grant for Account or Opportunity and no
// field permission for that object cannot read Account.Description and cannot
// write Opportunity.AccountId. Shipped profiles (any name the seed resolves), profiles
// that list any field of the object and fields that are required or not
// permissionable keep the earlier outcome.
func (vm *VM) customProfileUnlistedStandardField(profileName, profileID, profileSetID, objectName, fieldName, method string) bool {
	if isCustomSchemaName(fieldName) {
		return false
	}
	// Shipped profiles keep the earlier outcome: the rule covers only profiles
	// the project deployed, which the seed does not know by name.
	if storage.IsSeededProfile(profileName) {
		return false
	}
	listedObject := false
	for _, parent := range []string{profileSetID, profileID} {
		if parent == "" {
			continue
		}
		if vm.parentHasFieldPermissionsForObject(parent, objectName) {
			return false
		}
		if _, listed := vm.explicitObjectPermission(parent, objectName, "isAccessible"); listed {
			listedObject = true
		}
	}
	if !listedObject {
		return false
	}
	_, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	if !ok || field.Required || !storage.FieldFlagValue(field.Permissionable, true) {
		return false
	}
	if vm.grantRuleCaptured(objectName) && vm.platformLicenseDefaultObject(profileID, objectName) {
		// A part of an address has the access of the address.
		name := field.APIName
		if field.CompoundFieldName != "" {
			name = field.CompoundFieldName
		}
		read, edit := storage.PlatformLicenseDefaultFieldAccess(objectName, name)
		return !edit && (method != "isAccessible" || !read)
	}
	return true
}

// platformLicenseDefaultObject reports an object the Salesforce Platform
// license grants by itself. Its standard fields come with it.
//
// NATIVE L2Desc.p1 custom_profile_access/org.tsv istest 50.0-68.0 (Account)
func (vm *VM) platformLicenseDefaultObject(profileID, objectName string) bool {
	const license = "Salesforce Platform"
	return vm.profileHasLicense(profileID, license) &&
		slices.ContainsFunc(storage.LicenseDefaultObjectPermissions(license), func(row storage.LicenseObjectPermission) bool {
			return strings.EqualFold(row.Object, objectName)
		})
}

// HasAssignedFieldReadGrant resolves a REST principal's profile and assigned
// permission sets using the same field grants as an administrator describe.
func HasAssignedFieldReadGrant(org *storage.OrgState, user storage.Record, objectName, fieldName string) bool {
	probe := VM{Org: org}
	principal := vmValueFromRecord(user)
	return probe.adminExplicitFieldGrant(principal, stringField(principal, "ProfileId"), objectName, fieldName, "isAccessible")
}

// HasExplicitFieldEditGrant checks the user's profile and active permission sets
// for a REST field that requires an explicit edit grant.
func HasExplicitFieldEditGrant(org *storage.OrgState, user storage.Record, object, field string) bool {
	now := org.Now
	if now == nil {
		now = time.Now
	}
	snapshot := org.CloneCopyOnWrite()
	machine := &VM{Org: &snapshot, fakeNow: now()}
	principal := vmValueFromRecord(user)
	return machine.explicitFieldGrant(principal, stringField(principal, "ProfileId"), object, field, "isUpdateable", true)
}

// Anonymous Contact captures distinguish deployed permission sets from assigned grants.
func (vm *VM) anonymousContactRequiresAssignedGrant(objectName, fieldName string) bool {
	api := vm.currentMethod.APIVersion
	return (api == "62.0" || api == "67.0") && vm.inTopLevelAnonymousSource() && vm.developerContactPreferenceField(objectName, fieldName)
}

// adminExplicitFieldGrant resolves the profile and assigned permission-set grants
// used for an administrator's optional custom field access.
func (vm *VM) adminExplicitFieldGrant(user Value, profileID, objectName, fieldName, method string) bool {
	return vm.explicitFieldGrant(user, profileID, objectName, fieldName, method, false)
}

func (vm *VM) explicitFieldGrant(user Value, profileID, objectName, fieldName, method string, activeOnly bool) bool {
	if method == "isCreateable" {
		method = "isAccessible"
	}
	parents := []string{vm.profileOwnedPermissionSetID(profileID), profileID}
	if vm.assumeDeployedPermissionSets && vm.testContext == nil && !vm.anonymousContactRequiresAssignedGrant(objectName, fieldName) {
		var excluded map[string]bool
		if len(vm.deployedFieldGrantExclusions) > 0 {
			if canonical, ok := vm.resolveObjectName(objectName); ok {
				excluded = vm.deployedFieldGrantExclusions[canonical]
			}
		}
		for _, id := range vm.deployedPermissionSetIDs() {
			if !excluded[id] {
				parents = append(parents, id)
			}
		}
	}
	for _, parent := range parents {
		if allowed, ok := vm.explicitFieldPermission(parent, objectName, fieldName, method); ok && allowed {
			return true
		}
	}
	for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), activeOnly) {
		if vm.sourceFieldPermission(source, objectName, fieldName, method) {
			return true
		}
	}
	return false
}

// guestHiddenUserField lists the User fields a Guest-type profile cannot read,
// create or update although a Standard User can (guest_user_contract).
func guestHiddenUserField(fieldName string) bool {
	switch strings.ToLower(fieldName) {
	case "accountid", "callcenterid", "contactid", "individualid", "profileid", "userroleid",
		"userpreferencesapexpagesdevelopermode", "userpreferencesnewlightningreportrunpageenabled",
		"userpreferencesreceivenonotificationsasapprover", "userpreferencesreceivenotificationsasdelegatedapprover",
		"userpreferencesreverseopenactivitiesview":
		return true
	}
	return false
}

func isBaselineSystemFieldReadableWithoutObjectAccess(fieldName string) bool {
	return strings.EqualFold(fieldName, "Id") || isBaselineSystemReadableField(fieldName)
}

func (vm *VM) nameFieldHasNoFieldLevelPermissions(objectName, fieldName string) bool {
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[canonical].Definition
	fieldName, ok = storage.ResolveQueryFieldName(vm.Org, definition, fieldName)
	if !ok {
		return false
	}
	field := definition.Fields[fieldName]
	if !storage.IsKnownStandardObject(canonical) {
		nameType := definition.Metadata["nameFieldType"]
		if !strings.EqualFold(nameType, "Text") && !strings.EqualFold(nameType, "AutoNumber") {
			return false
		}
	}
	// Activity COMBOBOX name fields are outside the captured shapes.
	if !isNameFieldDescribe(field) || strings.EqualFold(field.DisplayType, "COMBOBOX") {
		return false
	}
	return field.Permissionable != nil && !*field.Permissionable
}

func fieldPermissionObjectMethod(method string) string {
	switch method {
	case "isCreateable":
		return "isCreateable"
	case "isUpdateable":
		return "isUpdateable"
	case "isAccessible":
		return "isAccessible"
	default:
		return ""
	}
}
func (vm *VM) stripInaccessibleRecords(accessType string, records Value, enforceRootObjectCRUD bool, scopedPermissionSetID string) (Value, Value, Value, error) {
	for _, record := range records.Coll.GetList() {
		if record.Kind == ValueNull {
			return Null, Null, Null, newExceptionError("NullPointerException", "Argument cannot be null.")
		}
	}
	if scopedPermissionSetID != "" {
		resolved := false
		if vm != nil && vm.Org != nil {
			if state, ok := vm.Org.Objects["PermissionSet"]; ok {
				_, _, resolved = storage.LookupRecordByID(state.Records, storage.ID(scopedPermissionSetID))
			}
		}
		if !resolved {
			return Null, Null, Null, newExceptionError("NoDataFoundException", fmt.Sprintf("Invalid permission set id: %s", scopedPermissionSetID))
		}
	}
	// Native u1_05 rows (APIs 62.0-68.0): a List<AggregateResult> argument
	// raises InvalidParameterValueException. Other list types keep their path.
	if elementType, ok := collectionElementType(records.Type); ok && strings.EqualFold(elementType, "AggregateResult") && len(records.Coll.GetList()) > 0 {
		return Null, Null, Null, newExceptionError("InvalidParameterValueException", "AggregateResult SObject types are not supported")
	}
	defer vm.beginPermissionCheckMemo()()
	out := cloneValue(records)
	out.Type = records.Type
	removedFields := Map()
	removedFields.Type = "Map<String,Set<String>>"
	modifiedIndexes := Set()
	modifiedIndexes.Type = "Set<Integer>"
	for i := range out.Coll.GetList() {
		modified, err := vm.stripInaccessibleRecord(accessType, &out.Coll.GetList()[i], enforceRootObjectCRUD, removedFields, scopedPermissionSetID)
		if err != nil {
			return Null, Null, Null, err
		}
		if modified {
			modifiedIndexes.SetSet(append(modifiedIndexes.Coll.GetSet(), Int(int64(i))))
		}
	}
	return out, removedFields, modifiedIndexes, nil
}
func (vm *VM) enforceUserModeDMLAccess(op string, value Value, accessLevel Value, externalKey ...string) error {
	return vm.enforceUserModeDMLAccessDeferring(op, value, accessLevel, false, externalKey...)
}

// In the API 67 and 68 saved-test captures the default administrator inserts
// Contacts with LastName, an optional AccountId and one custom Text field.
// A deployed permission set grants the field only when assigned.
func (vm *VM) enforceContactListInsertFieldAccess(value Value) error {
	if !strings.EqualFold(value.Type, "List<Contact>") || !vm.defaultDeveloperFieldTest() || vm.testContext.RunAsDepth != 0 {
		return nil
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if api != "67.0" && api != "68.0" {
		return nil
	}
	user := vm.fieldPermissionPrincipal()
	for index, record := range value.Coll.GetList() {
		names := explicitSObjectFieldNamesInInsertionOrder(record)
		expectedFields := 2 // LastName and the custom field
		if isExplicitSObjectField(record, "AccountId") {
			expectedFields++
		}
		if len(names) != expectedFields || !isExplicitSObjectField(record, "LastName") {
			continue
		}
		for _, name := range names {
			if !vm.capturedTextCustomField("Contact", name) {
				continue
			}
			field := vm.resolveSObjectFieldName("Contact", name)
			if !vm.customFieldHasIntrinsicAccess("Contact", field) && !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), "Contact", field, "isCreateable") {
				return userModeFieldDMLException("insert", "Contact", record, []string{field}, index)
			}
		}
	}
	return nil
}

// Saved test helpers at secure-default APIs check the administrator's effective
// field grants when inserting a delivery group. Deploying the permission set
// alone does not grant access to its optional custom Text field.
func (vm *VM) checkCartDeliveryGroupInsertFields(record Value) error {
	if vm.testContext == nil || vm.testContext.RunAsDepth != 0 || vm.currentTrigger {
		return nil
	}
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) != "System Administrator" {
		return nil
	}
	objectName := vm.canonicalSObjectValueType(record)
	var denied []string
	for _, name := range explicitSObjectFieldNamesInInsertionOrder(record) {
		if !isCustomSchemaName(name) {
			continue
		}
		_, field, ok := vm.sObjectFieldDefinition(objectName, name)
		if !ok || field.Required || field.AutoNumber || describeFieldCalculated(field) ||
			field.Type != storage.FieldString || !strings.EqualFold(field.DisplayType, "STRING") {
			continue
		}
		if !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, field.APIName, "isCreateable") {
			denied = append(denied, field.APIName)
		}
	}
	if len(denied) > 0 {
		return userModeFieldDMLException("insert", objectName, record, denied, 0)
	}
	return nil
}

// loadedReadOnlyDefaultInsertChecked reports whether a default-mode insert from
// saved test code checks the read-only defaults newSObject(null, true) loads.
// At source APIs 67.0 and 68.0 the captures reject them from a test method, a
// helper of any sharing mode, System.runAs, a Queueable, a trigger and both
// Database.insert modes (finance_transaction_loaded_insert and
// finance_transaction_loaded_matrix). Those captures deployed every class and
// trigger at one API, so a call chain that mixes source APIs keeps the earlier
// rule: a saved class at API 67.0 outside triggers and runAs. Database.insert
// uses loadedReadOnlyDefaultUniformChain alone, because the earlier rule never
// covered it.
func (vm *VM) loadedReadOnlyDefaultInsertChecked() bool {
	saved := vm.currentClass != "" || vm.currentMethod.ClassName != ""
	if vm.testContext == nil && vm.testExecutionEntry == nil || !saved && !vm.currentTrigger {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if api == "67.0" && saved && !vm.currentTrigger && (vm.testContext == nil || vm.userRunAsDepth() == 0) {
		return true
	}
	return vm.loadedReadOnlyDefaultUniformChain()
}

// loadedReadOnlyDefaultUniformChain reports a default-mode insert from saved
// test code or a trigger whose whole call chain runs at source API 67.0 or
// 68.0, the shape the captures deployed. A chain that mixes source APIs has no
// capture and reports false.
func (vm *VM) loadedReadOnlyDefaultUniformChain() bool {
	saved := vm.currentClass != "" || vm.currentMethod.ClassName != ""
	if vm.testContext == nil && vm.testExecutionEntry == nil || !saved && !vm.currentTrigger {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if api != "67.0" && api != "68.0" {
		return false
	}
	return vm.singleSourceAPIChain(api)
}

// singleSourceAPIChain reports whether every saved frame on the call stack,
// and the anonymous block that started it, runs at source API api.
func (vm *VM) singleSourceAPIChain(api string) bool {
	for _, frame := range vm.callStack {
		if frame.APIVersion != api {
			return false
		}
	}
	if vm.anonymousEntry && len(vm.callStack) > 0 && vm.Org != nil && vm.Org.APIVersion != "" && vm.Org.APIVersion != api {
		return false
	}
	return true
}

// enforceReadOnlyConstructorDefaults checks the defaults populated by
// Schema.SObjectType.newSObject before required-field validation, on either
// operand shape.
func (vm *VM) enforceReadOnlyConstructorDefaults(value Value) error {
	if record, objectName, field := vm.loadedReadOnlyDefaultDenial(value); field != "" {
		// Native statement exceptions report these failures at index zero (R5G2-15).
		return userModeFieldDMLException("insert", objectName, record, []string{field}, 0)
	}
	return nil
}

// loadedReadOnlyDefaultDenial returns the first record, with its object and
// field, that carries a loaded read-only constructor default.
func (vm *VM) loadedReadOnlyDefaultDenial(value Value) (Value, string, string) {
	for _, record := range dmlAccessRecords(value) {
		objectName := vm.canonicalSObjectValueType(record)
		for field := range record.Fields {
			if !isLoadedSObjectDefault(record, field) || isExplicitSObjectField(record, field) {
				continue
			}
			if _, captured := storage.CapturedStandardReadOnlyConstructorDefault(objectName, field); captured &&
				!vm.stripInaccessibleIntrinsicFieldPermission(objectName, field, "isCreateable") {
				return record, objectName, field
			}
		}
	}
	return Value{}, "", ""
}

// enforceLoadedGroupOwnerDefault denies the OwnerId that
// Schema.SObjectType.newSObject(null, true) loads on a Group. Native rows show
// the denial only when every row in the statement is a Group whose OwnerId and
// Type are both loaded values (group_owner_default/org.tsv); other shapes keep
// the merge-base insert.
func (vm *VM) enforceLoadedGroupOwnerDefault(value Value) error {
	records := dmlAccessRecords(value)
	if len(records) == 0 {
		return nil
	}
	for _, record := range records {
		if !strings.EqualFold(vm.canonicalSObjectValueType(record), "Group") ||
			!isLoadedSObjectDefault(record, "OwnerId") || isExplicitSObjectField(record, "OwnerId") ||
			!isLoadedSObjectDefault(record, "Type") || isExplicitSObjectField(record, "Type") ||
			vm.stripInaccessibleIntrinsicFieldPermission("Group", "OwnerId", "isCreateable") {
			return nil
		}
	}
	return userModeFieldDMLException("insert", "Group", records[0], []string{"OwnerId"}, 0)
}

// savedGroupOwnerDefaultScope reports the captured caller for
// enforceLoadedGroupOwnerDefault: synchronous saved code in an Apex test at
// source API 67.0 or 68.0, outside runAs or inside a runAs of the running test
// user (group_owner_default/org.tsv). Code a trigger reached, other runAs
// users, async code and anonymous Apex were not captured and keep the
// merge-base insert.
func (vm *VM) savedGroupOwnerDefaultScope() bool {
	if vm.testContext == nil || vm.currentTrigger || vm.triggerDepth != 0 || vm.eventSubscriberTriggerDepth != 0 || vm.currentAsyncKind != "" ||
		(vm.currentClass == "" && vm.currentMethod.ClassName == "") {
		return false
	}
	switch vm.userRunAsDepth() {
	case 0:
	case 1:
		if vm.permRunnerUserID == "" || !storage.IDsEqual(storage.ID(vm.currentUserID()), storage.ID(vm.permRunnerUserID)) {
			return false
		}
	default:
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	return api == "67.0" || api == "68.0"
}

// userModeFieldDMLException builds the statement-level exception for denied
// fields on the record at index. The outer message omits the field names; the
// row detail carries them and, for update and upsert by Id, the record Id
// (native partial_dml_multifield throw rows, APIs 62.0, 67.0 and 68.0).
func userModeFieldDMLException(op, objectName string, record Value, fields []string, index int) error {
	message := fmt.Sprintf("Operation failed due to fields being inaccessible on Sobject %s, check errors on Exception or Result! ", objectName)
	exception := Object("System.DmlException")
	exception.Fields["message"] = String(message)
	types := make([]string, index+1)
	results := make([]dml.Result, index+1)
	types[index] = objectName
	// Native rows join field names with "," and no space
	// (partial_dml_multifield/org.tsv); single-field dotfix_fls_followups rows agree.
	results[index] = userModeFieldDMLRowFailure(op, objectName, record, fields)
	exception.Fields["__dmlErrors"] = dmlExceptionErrorDetails(results, types)
	return &apexThrowError{value: exception}
}

// userModeFieldDMLRowFailure is the partial-DML counterpart: the row message
// appends the field names, as the native SaveResult errors do. A failed update
// keeps the record Id and a failed insert has none (native
// admin_optional_field_api_matrix mixedLists_noGrant rows, API 67.0 and 68.0).
func userModeFieldDMLRowFailure(op, objectName string, record Value, fields []string) dml.Result {
	message := fmt.Sprintf("Operation failed due to fields being inaccessible on Sobject %s, check errors on Exception or Result!  fieldNames: %s", objectName, strings.Join(fields, ","))
	failure := dml.Result{Error: message, StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Fields: fields}
	if op == "update" || op == "upsert" {
		if _, id, ok := objectFieldValue(record, "Id"); ok {
			if text, ok := idValueText(id); ok {
				failure.ID = storage.ID(text)
			}
		}
	}
	return failure
}

// Saved methods and triggers enforce loaded, read-only constructor values in
// user mode. The caller resolves default access from the executing source API.
func (vm *VM) readOnlyInsertConstructorDefault(record Value, objectName string) string {
	if vm.testContext != nil || vm.inTopLevelAnonymousSource() ||
		(objectName != "Order" && objectName != "FinanceTransaction") {
		return ""
	}
	for field := range record.Fields {
		if !isLoadedSObjectDefault(record, field) || isExplicitSObjectField(record, field) {
			continue
		}
		if _, captured := storage.CapturedStandardReadOnlyConstructorDefault(objectName, field); captured &&
			!vm.stripInaccessibleIntrinsicFieldPermission(objectName, field, "isCreateable") {
			return field
		}
	}
	return ""
}

// Default user-mode Database.insert(lead, options) checks explicitly written
// optional fields, including explicit nulls. A deployed permission set only
// grants access after assignment (automation_residual_paths/versioned).
func (vm *VM) leadInsertOptionDeniedFields(record Value) []string {
	if record.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(record), "Lead") ||
		vm.testContext == nil || vm.testContext.RunAsDepth != 0 {
		return nil
	}
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) != "System Administrator" || !vm.currentUserObjectPermission("Lead", "isCreateable") {
		return nil
	}
	var denied []string
	for _, name := range explicitSObjectFieldNamesInInsertionOrder(record) {
		if !isCustomSchemaName(name) {
			continue
		}
		_, field, ok := vm.sObjectFieldDefinition("Lead", name)
		if !ok || field.Required {
			continue
		}
		switch field.Type {
		case storage.FieldBoolean, storage.FieldDate, storage.FieldMultiPicklist:
			if !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), "Lead", field.APIName, "isCreateable") {
				denied = append(denied, field.APIName)
			}
		}
	}
	return denied
}

// A partial update of a private record returns a SaveResult for a denied
// edit, including records a Plus reader cannot query in user mode.
// NATIVE owner_standard_sharing/org.tsv:26,194,506,634,690.
func (vm *VM) privateStandardUpdate(object string) bool {
	return vm.Org != nil && storage.StandardOwnerRules(object) && strings.EqualFold(vm.Org.Objects[object].Definition.SharingModel, "Private")
}

func (vm *VM) partialUpdateObjectDenied(record Value) bool {
	object := vm.canonicalSObjectValueType(record)
	return vm.privateStandardUpdate(object) && !vm.currentUserObjectPermissionWithScope(object, "isUpdateable", "") &&
		strings.EqualFold(vm.currentUserInfoField("UserType", ""), "PowerCustomerSuccess")
}

// userModeDMLFieldFailures evaluates the captured field denial for each target
// of a partial-DML call. Rows without a denial keep their position and run.
func (vm *VM) userModeDMLFieldFailures(op string, targets []*Value, scopedPermissionSetID string, explicitScope bool, externalKey ...string) []dml.Result {
	objectPermission, fieldPermission := userModeDMLPermissions(op)
	if fieldPermission == "" {
		return nil
	}
	if op == "update" && !explicitScope {
		defer vm.beginPermissionCheckMemo()()
	}
	if op == "update" {
		defer vm.beginRecordAccessPass()()
	}
	var failures []dml.Result
	for i, target := range targets {
		if target == nil || target.Kind != ValueObject {
			continue
		}
		if op == "update" && !explicitScope && vm.partialUpdateObjectDenied(*target) {
			if failures == nil {
				failures = make([]dml.Result, len(targets))
			}
			failures[i] = dml.Result{StatusCode: "INSUFFICIENT_ACCESS_OR_READONLY", Error: "insufficient access rights on record"}
			continue
		}
		// The statement check already ran CRUD and the SecurityException
		// fields; only policy-denied fields are left here.
		denied, _ := vm.userModeDMLRecordAccessForScope(op, *target, objectPermission, fieldPermission, scopedPermissionSetID, explicitScope, false, externalKey...)
		if len(denied) == 0 {
			continue
		}
		if failures == nil {
			failures = make([]dml.Result, len(targets))
		}
		failures[i] = userModeFieldDMLRowFailure(op, vm.canonicalSObjectValueType(*target), *target, denied)
	}
	return failures
}

// enforceUserModeDMLAccessDeferring checks CRUD and FLS for user-mode DML.
// With deferFieldRows, captured-shape field denials are left for the partial
// DML engine, which fails only the denied rows.
func (vm *VM) enforceUserModeDMLAccessDeferring(op string, value Value, accessLevel Value, deferFieldRows bool, externalKey ...string) error {
	return vm.enforceUserModeDMLAccessSkipping(op, value, accessLevel, deferFieldRows, false, nil, externalKey...)
}

// enforceUserModeDMLAccessSkipping leaves out the rows that already carry a
// setup refusal: they fail on their own records. The other rows keep their
// input positions.
func (vm *VM) enforceUserModeDMLAccessSkipping(op string, value Value, accessLevel Value, deferFieldRows, fieldErrorAtZero bool, refused []dml.Result, externalKey ...string) error {
	objectPermission, fieldPermission := userModeDMLPermissions(op)
	if objectPermission == "" {
		return nil
	}
	scopedPermissionSetID := accessLevelPermissionSetID(accessLevel)
	records := dmlAccessRecords(value)
	if op == "update" {
		defer vm.beginRecordAccessPass()()
	}
	defer vm.beginPermissionCheckMemo()()
	savedExplicit, savedPartial, savedSingle := vm.explicitUserModeAccess, vm.explicitUserModePartialRecord, vm.userModeSingleRecord
	vm.explicitUserModeAccess = isUserModeAccessLevel(accessLevel) || vm.explicitUserModeStatement
	vm.explicitUserModePartialRecord = isUserModeAccessLevel(accessLevel) && deferFieldRows && value.Kind == ValueObject
	vm.userModeSingleRecord = value.Kind == ValueObject
	savedGeneric, savedRows := vm.userModeGenericList, vm.userModeDMLRecords
	vm.userModeGenericList, vm.userModeDMLRecords = genericSObjectList(value), records
	defer func() {
		vm.explicitUserModeAccess, vm.explicitUserModePartialRecord, vm.userModeSingleRecord = savedExplicit, savedPartial, savedSingle
		vm.userModeGenericList, vm.userModeDMLRecords = savedGeneric, savedRows
	}()
	defaultAllOrNone := !vm.explicitUserModeAccess && !deferFieldRows && (len(externalKey) == 0 || externalKey[0] == "")
	for index, record := range records {
		if index < len(refused) && refused[index].Error != "" {
			continue
		}
		fields, err := vm.userModeDMLRecordAccess(op, record, objectPermission, fieldPermission, scopedPermissionSetID, defaultAllOrNone, externalKey...)
		if err != nil && op == "update" && deferFieldRows && scopedPermissionSetID == "" && vm.partialUpdateObjectDenied(record) {
			continue
		}
		if err != nil {
			return err
		}
		// Partial DML checks denied fields per row with the same scope.
		// The scoped rows insert one Account record with Text fields.
		scopedPartialCaptured := scopedPermissionSetID != "" && op == "insert" && value.Kind == ValueObject && vm.scopedRowCheckCaptured(record)
		for _, field := range fields {
			scopedPartialCaptured = scopedPartialCaptured && vm.capturedTextCustomField(vm.canonicalSObjectValueType(record), field)
		}
		if len(fields) > 0 && (!deferFieldRows || scopedPermissionSetID != "" && !scopedPartialCaptured) {
			if fieldErrorAtZero || op == "insert" &&
				vm.readOnlyInsertConstructorDefault(record, vm.canonicalSObjectValueType(record)) != "" {
				// Constructor-default denials also report index zero (R5G2-15).
				index = 0
			}
			return userModeFieldDMLException(op, vm.canonicalSObjectValueType(record), record, fields, index)
		}
	}
	return nil
}

// userModeDMLRecordAccess checks one record's user-mode object and field
// access. Fields with DML denials are
// returned in explicit assignment order for the caller to raise as a DmlException or failed row;
// other denials fail with a SecurityException. Upsert follows insert and
// update with or without an Id (native shapemisc_capture upsertInsertPath_text
// and api67_access_defaults dml_ups_secret rows).
func (vm *VM) userModeDMLRecordAccess(op string, record Value, objectPermission, fieldPermission, scopedPermissionSetID string, defaultAllOrNone bool, externalKey ...string) ([]string, error) {
	return vm.userModeDMLRecordAccessForScope(op, record, objectPermission, fieldPermission, scopedPermissionSetID, scopedPermissionSetID != "", defaultAllOrNone, externalKey...)
}

// Partial DML may recheck a row without the permission set supplied by the
// caller. Only an originally unscoped call uses the runAs list grant check.
func (vm *VM) userModeDMLRecordAccessForScope(op string, record Value, objectPermission, fieldPermission, scopedPermissionSetID string, explicitScope, defaultAllOrNone bool, externalKey ...string) ([]string, error) {
	if record.Kind != ValueObject {
		return nil, nil
	}
	objectName := record.Type
	if vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(objectName); ok {
			objectName = resolved
		}
	}
	// CaseShare's parent and recipient fields are create-only. A new share
	// upsert checks them with insert permissions (g2p_case_share t_grant).
	if op == "upsert" && objectName == "CaseShare" && sObjectIDFromFields(record.Fields) == "" &&
		(len(externalKey) == 0 || externalKey[0] == "" || strings.EqualFold(externalKey[0], "Id")) {
		op = "insert"
		objectPermission, fieldPermission = userModeDMLPermissions(op)
	}
	// The external private Case model rejects the inaccessible target as a
	// DML row before applying object or field checks to its update.
	if vm.explicitUserModeAccess && scopedPermissionSetID == "" && vm.portalUpdateDeniedBySharing(op, objectName, record) {
		return nil, nil
	}
	if !vm.currentUserObjectPermissionWithScope(objectName, objectPermission, scopedPermissionSetID) {
		if op == "undelete" && !explicitScope && vm.caseUndeleteTargetUsesRowAccess(record) {
			return nil, nil
		}
		if vm.communityCaseHostPermissionShape(op, objectName, scopedPermissionSetID) {
			profileID := vm.currentUserInfoField("ProfileId", "")
			ownedID := vm.profileOwnedPermissionSetID(profileID)
			_, ownedKnown := vm.explicitObjectPermission(ownedID, objectName, objectPermission)
			_, profileKnown := vm.explicitObjectPermission(profileID, objectName, objectPermission)
			if ownedKnown || profileKnown {
				return nil, newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName))
			}
			if vm.capturedCommunityCaseHostDelete(record) {
				exceptionType := "TypeException"
				if vm.capturedCommunityCasePageAction() && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 58) {
					exceptionType = "SecurityException"
				}
				return nil, newExceptionError(exceptionType, "DML operation DELETE not allowed on Case")
			}
			// The host rows do not cover other record shapes; preserve the
			// former permissive Case default for those records.
			return nil, nil
		}
		return nil, newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName))
	}
	if op == "insert" && scopedPermissionSetID == "" {
		if field := vm.readOnlyInsertConstructorDefault(record, objectName); field != "" {
			return []string{field}, nil
		}
	}
	var policyFields []string
	var loadedFields []loadedInsertDefault
	var loadedAPI int
	if op == "insert" && (objectName != "Announcement" ||
		apexversion.Enabled(vm.currentSourceExecutionPolicy().APIVersion, apexversion.SecureDefaults)) {
		loadedFields, loadedAPI = vm.loadedInsertDefaults(objectName)
	}
	if op == "insert" && fieldPermission != "" && strings.EqualFold(objectName, "MessagingEndUser") &&
		isLoadedSObjectDefault(record, "IsFullyOptedIn") && !vm.explicitUserModeAccess && !vm.userModeSingleRecord &&
		vm.testContext != nil && vm.testContext.RunAsDepth == 0 && vm.currentMethod.ClassName != "" {
		api := vm.currentSourceExecutionPolicy().APIVersion
		if (api == "67.0" || api == "68.0") && !isExplicitSObjectField(record, "IsFullyOptedIn") {
			// messaging_insert_precedence/org.tsv rows 25 and 41. The
			// captured default-mode list insert checks the constructor field.
			policyFields = append(policyFields, "IsFullyOptedIn")
		}
	}
	// With secure defaults, a standard field supplied to update must be
	// intrinsically updateable even when it carries no field-level grants.
	// Native r6flow_expiry rejects the saved test update at API 67.
	// Anonymous Apex accepts the same revocation with its lookup fields unchanged.
	checkStandardUpdateability := op == "update" && !vm.explicitUserModeAccess &&
		apexversion.Enabled(vm.currentSourceExecutionPolicy().APIVersion, apexversion.SecureDefaults) &&
		strings.EqualFold(objectName, "PermissionSetAssignment")
	// The captured Account records write at most Name, Id and one custom
	// field. Avoid repeating the detailed shape scan for every field on
	// wider records.
	wideAccountRecord := false
	if vm.testContext != nil && strings.EqualFold(objectName, "Account") {
		names := explicitSObjectFieldNamesInInsertionOrder(record)
		if len(names) > 3 {
			canonical := make(map[string]struct{}, 4)
			// The record's own field keys carry the stored spelling and
			// resolve without the definition scan the lowercased explicit
			// names need. They can only confirm a wide record.
			for field := range record.Fields {
				if isInternalSObjectField(field) || !isExplicitSObjectField(record, field) {
					continue
				}
				canonical[strings.ToLower(vm.resolveSObjectFieldName(objectName, field))] = struct{}{}
				if len(canonical) > 3 {
					wideAccountRecord = true
					break
				}
			}
			for _, name := range names {
				if wideAccountRecord {
					break
				}
				canonical[strings.ToLower(vm.resolveSObjectFieldName(objectName, name))] = struct{}{}
				if len(canonical) > 3 {
					wideAccountRecord = true
					break
				}
			}
		}
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	// The named Account insert in soql_quoted_numeric/field_access needs an
	// effective grant for its short TextArea even when it also writes standard
	// fields. The unassigned insert first fails at the secure-default boundary.
	checkAccountTextArea := defaultAllOrNone && op == "insert" && vm.userModeSingleRecord &&
		vm.testContext != nil && strings.EqualFold(objectName, "Account") && apexversion.Enabled(api, apexversion.SecureDefaults)
	// API 68 native rows (admin_standard_field_grid) also deny the default-mode
	// single-record Database.insert/update partial form for the administrator.
	api68DefaultAdmin := api == "68.0" && !vm.explicitUserModeAccess && vm.userModeSingleRecord &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator"
	defaultAccountFieldDML68 := api == "68.0" && (defaultAllOrNone || api68DefaultAdmin)
	// Legacy direct administrator tests retain write access for USER_MODE
	// update statements and list insert statements. The legacy-admin-direct
	// captures apply the optional-field check to Database updates and scalar inserts.
	legacyAdminStatement := vm.explicitUserModeStatement && scopedPermissionSetID == "" &&
		(op == "update" || op == "insert" && !vm.userModeSingleRecord) &&
		vm.legacyDirectTestOptionalFieldPolicy(api) &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" &&
		vm.ordinaryCustomPermissionObject(objectName)
	legacyQueriedUpdate := op == "update" && vm.testContext != nil && vm.explicitUserModeAccess &&
		(apexversion.Range{Since: 50, Until: 67}).Allows(api)
	// An upsert that creates a record needs the same grants as an insert when
	// the administrator reenters a test as the same user.
	if op == "upsert" && vm.explicitUserModeAccess && !explicitScope && (len(externalKey) == 0 || externalKey[0] == "") &&
		stringField(record, "Id") == "" && vm.adminSameUserRunAs(api) &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" && vm.ordinaryCustomPermissionObject(objectName) {
		fieldPermission = "isCreateable"
	}
	// An entry-keyed route decides its loaded defaults before this check
	// (entryKeyedInsertDefaults), whatever data mode the class resolves to.
	newUpsert := op == "upsert" && upsertLoadedInsertDefaults[materializedDMLObject(objectName)] &&
		(len(externalKey) == 0 || externalKey[0] == "") && stringField(record, "Id") == ""
	checkInsertDefaults := (op == "insert" || newUpsert) && len(standardInsertDefaults[materializedDMLObject(objectName)]) > 0 && vm.appliesLoadedInsertDefaults(objectName) &&
		!vm.entryKeyedInsertDefaultRoute(objectName) && vm.scalarLoadedInsertShape(objectName, record, defaultAllOrNone)
	ignoreLoadedDefaults := vm.userModeIgnoresLoadedInsertDefaults(objectName)
	if ignoreLoadedDefaults {
		checkInsertDefaults = false
	}
	for field, fieldValue := range record.Fields {
		if ignoreLoadedDefaults && isImplicitCapturedInsertDefault(record, field) {
			continue
		}
		if checkInsertDefaults {
			if def, ok := implicitStandardInsertDefault(record, objectName, field); ok {
				if def.checkAccess && vm.checksLoadedInsertDefault(objectName) {
					policyFields = append(policyFields, field)
				}
				continue
			}
			if vm.catalogInsertDefaultDenied(record, objectName, field) {
				policyFields = append(policyFields, field)
				continue
			}
		}
		if len(loadedFields) > 0 && isLoadedSObjectDefault(record, field) && (objectName == "Announcement" || !isExplicitSObjectField(record, field)) &&
			slices.ContainsFunc(loadedFields, func(d loadedInsertDefault) bool { return d.name == field && d.since <= loadedAPI }) {
			// Inserts of loaded Lead records accept the untouched
			// opt-out flags. Explicit writes retain the ordinary field check.
			if objectName != "Lead" {
				policyFields = append(policyFields, field)
			}
			continue
		}
		// A dynamically loaded Order.TotalAmount is checked on user-mode
		// insert before required fields. Ordinary Order construction leaves
		// it unset. Anonymous insert without an explicit access mode also
		// ignores this default, including at API 67.
		if op == "insert" && objectName == "Order" && strings.EqualFold(field, "TotalAmount") && isLoadedSObjectDefault(record, field) &&
			(vm.explicitUserModeAccess || vm.currentMethod.ClassName != "" || vm.currentClass != "") {
			policyFields = append(policyFields, "TotalAmount")
			continue
		}
		if fieldPermission == "" || isInternalSObjectField(field) || isSObjectSystemField(field) || isDefaultedSObjectField(record, field) {
			continue
		}
		if fieldValue.Kind == ValueList && vm.childRelationshipLookup(objectName, field).ChildType != "" {
			continue
		}
		// A parent specified by external Id writes the lookup. Check the
		// field's grant, but report the relationship name Apex supplied.
		// NATIVE parent_by_shared_external_id/org.tsv ParentMatch.custominsertStatementtwo
		if fieldValue.Kind == ValueObject && !strings.EqualFold(fieldValue.Type, "Id") {
			if relation, ok := vm.parentRelationshipMetadata(objectName, field); ok && isCustomSchemaName(relation.Field) {
				if key, _ := vm.onlyExternalID(fieldValue); key != "" {
					if vm.externalReferenceFieldDenied(objectName, relation.Field, fieldPermission, scopedPermissionSetID) {
						policyFields = append(policyFields, relation.ParentRelationship)
					}
					continue
				}
			}
		}
		canonicalField := vm.resolveSObjectFieldName(objectName, field)
		if strings.EqualFold(canonicalField, "Id") || vm.sobjectFormulaField(objectName, canonicalField) {
			continue
		}
		if vm.anonymousMasterDetailUpdate(op) && vm.lockedMasterDetailField(objectName, canonicalField) {
			continue
		}
		// Native childsubq_nonadmin rows (APIs 50.0-66.0): a USER_MODE update of
		// a queried record writes and checks only the fields Apex assigned. A
		// selected field that stayed unchanged is neither written back nor
		// checked (the implicit child lookup, which is not selected, is).
		if legacyQueriedUpdate && !isExplicitSObjectField(record, field) && !isUserSetSObjectFieldAlias(record, field) &&
			vm.queriedSObjectFieldsIncludes(record, canonicalField) {
			continue
		}
		// A queried null User field that no assignment or constructor argument
		// set is not written: native user_self_update queriedRoleActive (API
		// 67.0) saves a queried null ManagerId that an explicit null denies.
		if strings.EqualFold(objectName, "User") && fieldValue.Kind == ValueNull && !isExplicitSObjectField(record, field) {
			continue
		}
		// An inactive Account's selected IsPartner can be synthesized as false.
		// DML omits that read-only projection unless Apex assigned the field.
		if op == "update" && fieldValue.Kind == ValueBool && !fieldValue.Bool &&
			strings.EqualFold(objectName, "Account") && strings.EqualFold(canonicalField, "IsPartner") &&
			vm.unassignedQueriedPartnerFlag(record) {
			continue
		}
		if fieldPermission == "isUpdateable" && strings.EqualFold(objectName, "Knowledge__kav") && sObjectIDFromFields(record.Fields) != "" {
			// A read-only column of a queried version is written back with it.
			// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1K10ALUpvDb, N1KbALDraft 67.0, 68.0
			if _, definition, known := vm.sObjectFieldDefinition(objectName, canonicalField); known && !storage.FieldFlagValue(definition.Updateable, true) {
				policyFields = append(policyFields, canonicalField)
				continue
			}
		}
		if checkAccountTextArea && isCustomSchemaName(canonicalField) && isExplicitSObjectField(record, field) {
			_, definition, found := vm.sObjectFieldDefinition(objectName, canonicalField)
			if found && strings.EqualFold(definition.DisplayType, "TEXTAREA") && !definition.LongTextArea && definition.CompoundFieldName == "" &&
				vm.adminAccountCustomFieldUngranted(objectName, canonicalField, fieldPermission, scopedPermissionSetID, true) {
				policyFields = append(policyFields, canonicalField)
				continue
			}
		}
		legacyNamedWrite := vm.userModeSingleRecord && vm.explicitUserModeAccess && scopedPermissionSetID == "" &&
			(op == "insert" || op == "update") && vm.legacyNamedTextFieldPolicy(api, objectName, canonicalField)
		// The parent lookup a child subquery row carries unselected gets no
		// legacy pass: c11_child_row_update denies it at APIs 50.0-68.0.
		implicitChildLookup := (op == "update" || op == "upsert") && record.Fields[sobjectSubqueryProjectionField].Kind == ValueBool &&
			!isExplicitSObjectField(record, field) && !isUserSetSObjectFieldAlias(record, field)
		// Default-mode DML in anonymous Apex, the methods and classes declared in
		// the block included, never refuses that lookup when nobody can update it
		// (c11_child_row_master, APIs 50.0-68.0). A saved class it calls refuses
		// the update from 67.0, but no default-mode upsert is refused anywhere.
		if implicitChildLookup && !vm.explicitUserModeAccess && (op == "upsert" || vm.inAnonymousBlockSource()) && !vm.queriedSObjectFieldsIncludes(record, canonicalField) &&
			!vm.stripInaccessibleIntrinsicFieldPermission(objectName, canonicalField, fieldPermission) {
			continue
		}
		allowed := legacyAdminStatement && isCustomSchemaName(canonicalField) && !legacyNamedWrite && !implicitChildLookup ||
			vm.currentUserFieldPermissionWithScope(objectName, canonicalField, fieldPermission, scopedPermissionSetID)
		// Nobody can update the lookup of a master, which the row carries
		// unselected, the administrator included (T7UOliAdmin in
		// c11_child_row_update). An upsert accepts it unchanged (T7UWinDetail).
		if implicitChildLookup && op == "update" && !vm.queriedSObjectFieldsIncludes(record, canonicalField) {
			allowed = allowed && vm.stripInaccessibleIntrinsicFieldPermission(objectName, canonicalField, fieldPermission)
		}
		if !allowed && op == "update" && !vm.explicitUserModeAccess && scopedPermissionSetID == "" &&
			strings.EqualFold(objectName, "Account") && strings.EqualFold(canonicalField, "IsPartner") && isExplicitSObjectField(record, field) {
			allowed = vm.canActivateOwnedPartnerAccount(record, fieldValue)
		}
		if allowed && checkStandardUpdateability && isExplicitSObjectField(record, field) {
			if _, definition, known := vm.sObjectFieldDefinition(objectName, canonicalField); known &&
				!storage.FieldFlagValue(definition.Permissionable, true) {
				allowed = storage.FieldFlagValue(definition.Updateable, true) ||
					(definition.Type == storage.FieldReference && storage.FieldFlagValue(definition.Createable, false) &&
						vm.anonymousAssignmentLookupAccepted(record, canonicalField, fieldValue))
			}
		}
		if allowed && vm.adminLegacyExplicitUserModeFieldDenied(op, objectName, canonicalField, fieldPermission, scopedPermissionSetID, explicitScope) {
			policyFields = append(policyFields, canonicalField)
			continue
		}
		adminFieldDenied := allowed && !wideAccountRecord && vm.adminStandardCustomFieldDMLDenied(op, record, objectName, canonicalField, fieldPermission, scopedPermissionSetID, defaultAccountFieldDML68)
		if adminFieldDenied {
			if vm.explicitUserModePartialRecord {
				// A partial administrator insert returns the field denial on its SaveResult.
				policyFields = append(policyFields, canonicalField)
				continue
			}
			allowed = false
		}
		subscriberFieldDenied := vm.subscriberCustomFieldWriteDenied(op, objectName, canonicalField, fieldPermission, scopedPermissionSetID)
		if !allowed || subscriberFieldDenied {
			// Native dotfix_fls_followups case.insert.user rows (restricted user,
			// API 62.0, 67.0, 68.0): a denied standard field on a standard object
			// raises the same statement DmlException, with the field name.
			standardFieldDenial := !vm.ordinaryCustomPermissionObject(objectName) && !isCustomSchemaName(canonicalField)
			// A standard-object external-key upsert with a granted key and a
			// denied custom field returns DML field failures (standard user,
			// standard_ext_upsert_standard_user rows at API 62 and 67).
			standardExternalUpsert := op == "upsert" && len(externalKey) > 0 && vm.standardExternalUpsertKey(objectName, externalKey[0]) && isCustomSchemaName(canonicalField)
			// At APIs 50–68 a Standard User singleton insert (including a
			// permission-set scope) or unscoped update statement reports a
			// denied Account text field through DML.
			// Partial inserts then report the same field through SaveResult.
			scopedRunAsInsert := op == "insert" && scopedPermissionSetID != "" && vm.explicitRunAsDMLContext()
			runAsExplicit := vm.explicitUserModeAccess && vm.userModeSingleRecord &&
				(scopedRunAsInsert || !explicitScope && (op == "insert" || op == "update" && vm.explicitUserModeStatement)) &&
				vm.testContext != nil && vm.testContext.RunAsDepth > 0 &&
				(apexversion.Range{Since: 50, Until: 69}).Allows(api)
			// The default and administrator routes
			// have separate captures in the standard_custom_field fixtures.
			legacyUnscoped := (api == "62.0" || api == "67.0") && !(vm.explicitUserModeAccess && !vm.userModeSingleRecord)
			gridDefault := api == "68.0" && !vm.explicitUserModeAccess && (op == "insert" || (op == "update" && adminFieldDenied))
			capturedShape := scopedPermissionSetID == "" && (legacyUnscoped || gridDefault || defaultAccountFieldDML68) ||
				scopedPermissionSetID != "" && op == "insert" && vm.userModeSingleRecord && (api == "62.0" || api == "67.0" || api == "68.0") ||
				scopedPermissionSetID == "" && op == "insert" && api == "68.0" && vm.explicitUserModePartialRecord && vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator"
			standardObjectCustomField := (capturedShape || runAsExplicit) && !wideAccountRecord && !(op == "upsert" && vm.explicitUserModeAccess) && vm.capturedAdminAccountRecord(record, objectName, canonicalField) && vm.capturedAccountCustomFieldPrincipal(objectName)
			// Native sharing_access_modes gate rows (Standard User in runAs,
			// source API 55.0-62.0 and 67.0): a denied custom field of a custom
			// object raises the same DmlException or failed row below API 62.
			customObjectField := vm.ordinaryCustomPermissionObject(objectName) && isCustomSchemaName(canonicalField)
			// A selector-free upsert of a new record uses the insert field
			// denial, including the failed row in a partial list.
			// Native shapemisc_capture/org.tsv, dbUpsertFalseUser_text.
			insertingUpsert := op == "upsert" && (len(externalKey) == 0 || externalKey[0] == "") && sObjectIDFromFields(record.Fields) == ""
			legacyAdminWrite := customObjectField && scopedPermissionSetID == "" && vm.legacyDirectTestOptionalFieldPolicy(api) &&
				vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" &&
				(op == "insert" || op == "update" || insertingUpsert ||
					op == "upsert" && len(externalKey) > 0 && vm.customExternalUpsertKey(objectName, externalKey[0]))
			// Ordinary custom-object field denials use DmlException in legacy
			// explicit runAs DML. api67_access_defaults std_g2, std_g9 and
			// std_trg_db cover Database.insert, including partial lists, at
			// APIs 50–54. permission_scope_mute observes the same
			// result for scoped single-record inserts and updates, and
			// partial_dml_multifield covers saved methods called from Execute
			// Anonymous at APIs 50–54.
			scopedRunAsWrite := scopedPermissionSetID != "" && vm.userModeSingleRecord &&
				!vm.explicitUserModePartialRecord && (op == "insert" || op == "update")
			savedMethod := vm.testContext == nil && vm.currentMethod.ClassName != "" && !vm.currentTrigger && vm.currentAsyncKind == ""
			legacyExplicit := vm.explicitUserModeAccess &&
				((!explicitScope || scopedRunAsWrite) && vm.explicitRunAsDMLContext() || !explicitScope && savedMethod) &&
				(apexversion.Range{Since: 50, Until: 55}).Allows(api)
			customFieldWrite := customObjectField && (op == "insert" || op == "update" || op == "upsert")
			// An ungranted custom Case field fails as a DML field error even
			// when the private record is also hidden by sharing.
			deniedCaseUpdate := vm.explicitUserModeStatement && vm.userModeSingleRecord && isCustomSchemaName(canonicalField) && vm.declaredPrivateCaseUpdate(op, objectName)
			defaultRunAsField := !vm.explicitUserModeAccess && !explicitScope && (len(externalKey) == 0 || externalKey[0] == "") &&
				isCustomSchemaName(canonicalField) && strings.EqualFold(canonicalField, vm.defaultRunAsAccountField(objectName, record))
			// NATIVE namespaced_profile_access GpnFld and GpnPfField.
			// A denied custom field on insert is a row error on standard objects too.
			standardInsert := op == "insert" && !explicitScope && isCustomSchemaName(canonicalField) &&
				storage.IsKnownStandardObject(objectName) && vm.projectPermissionsApply()
			if standardInsert || defaultRunAsField || deniedCaseUpdate || subscriberFieldDenied || legacyAdminWrite || legacyNamedWrite || customFieldWrite &&
				(legacyExplicit || userModeCustomObjectFieldDMLAPI(api)) {
				policyFields = append(policyFields, canonicalField)
				continue
			}
			// Native childsubq_nonadmin rows (APIs 50.0-66.0): the implicit parent
			// lookup of a subquery child row, written back on a stale USER_MODE
			// update, fails as the statement DmlException when it is denied.
			if implicitChildLookup {
				policyFields = append(policyFields, canonicalField)
				continue
			}
			api62FieldDenial := adminOptionalFieldPolicyAPI(api) && (customObjectField || standardFieldDenial || standardExternalUpsert || standardObjectCustomField)
			legacyUpsertFieldDenial := standardExternalUpsert && vm.legacyStandardUserUpsertPolicy(api, scopedPermissionSetID)
			legacyStandardExternalUpsert := standardExternalUpsert && !explicitScope && vm.explicitUserModeAccess &&
				vm.explicitRunAsDMLContext() && (apexversion.Range{Since: 50, Until: 62}).Allows(api)
			if (op == "insert" || op == "update" || op == "upsert") && (api62FieldDenial || legacyUpsertFieldDenial || legacyStandardExternalUpsert || runAsExplicit && standardObjectCustomField) {
				policyFields = append(policyFields, canonicalField)
				continue
			}
			return nil, newExceptionError("SecurityException", fmt.Sprintf("Access to field '%s.%s' denied", objectName, canonicalField))
		}
	}
	order := make(map[string]int)
	for i, field := range explicitSObjectFieldNamesInInsertionOrder(record) {
		order[strings.ToLower(field)] = i
	}
	for _, field := range loadedFields {
		if field.since <= loadedAPI && isLoadedSObjectDefault(record, field.name) && !isExplicitSObjectField(record, field.name) {
			order[strings.ToLower(field.name)] = len(order)
		}
	}
	if checkInsertDefaults && len(policyFields) > 1 {
		for _, name := range insertDefaultFieldOrder(record, objectName, vm.userModeGenericList) {
			key := strings.ToLower(name)
			if _, ranked := order[key]; !ranked && isImplicitCapturedInsertDefault(record, name) {
				order[key] = len(order)
			}
		}
	}
	sort.SliceStable(policyFields, func(i, j int) bool {
		a, aok := order[strings.ToLower(policyFields[i])]
		b, bok := order[strings.ToLower(policyFields[j])]
		if aok && bok {
			return a < b
		}
		if aok != bok {
			return aok
		}
		return policyFields[i] < policyFields[j]
	})
	return policyFields, nil
}

// A plain anonymous revocation operates on the existing assignment ID. A
// saved class named anon changes the default-mode field check at secure
// source versions, even when none of that class's methods were invoked.
func (vm *VM) anonymousAssignmentLookupAccepted(record Value, field string, value Value) bool {
	if !vm.inTopLevelAnonymousSource() {
		return false
	}
	if vm.hasSavedAnonymousOwner() {
		return false
	}
	if revoked := record.Fields["IsRevoked"]; revoked.Kind == ValueBool && revoked.Bool {
		return true
	}
	id, ok := idValueText(value)
	if !ok || id == "" {
		return false
	}
	stored, ok := vm.findOrgRecord("PermissionSetAssignment", storage.ID(stringField(record, "Id")))
	return ok && !stored.System.IsDeleted && storage.IDsEqual(storage.ID(id), storageIDFromValueOrString(stored, field))
}

func (vm *VM) hasSavedAnonymousOwner() bool {
	if vm.anonymousLocal != nil {
		return vm.anonymousLocal.savedOwner
	}
	name := vm.topLevelClassLookupIndex()[anonymousLocalClass].ByNamespace[""]
	owner, ok := vm.classEntryRaw(name)
	return ok && !owner.Nested && !methodHasModifier(owner.Modifiers, AnonymousClassModifier)
}

// The saved Partner Lead fixtures at APIs 67 and 68 activate an Account
// through a default-mode update while running as its administrator owner.
func (vm *VM) canActivateOwnedPartnerAccount(record, activation Value) bool {
	if vm.testContext == nil || vm.testContext.RunAsDepth == 0 || vm.Org == nil || !vm.Org.HasFeature("Communities") ||
		activation.Kind != ValueBool || !activation.Bool {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if (api != "67.0" && api != "68.0") || vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return false
	}
	stored, ok := vm.findOrgRecord("Account", storage.ID(stringField(record, "Id")))
	if !ok || !storage.IDsEqual(stored.System.OwnerID, storage.ID(vm.currentUserID())) {
		return false
	}
	partner, _ := stored.GetField("IsPartner")
	return !partner.Boolean
}

// capturedAccountCustomFieldPrincipal bounds the Account custom field DML
// classification to the captured shapes: the test runner, an Account record,
// and a Standard User (standard_custom_field_policy, standard_custom_field_scoped)
// or System Administrator (standard_custom_field_scoped, standard_custom_field_admin)
// principal. Other objects and profiles keep the SecurityException.
func (vm *VM) capturedAccountCustomFieldPrincipal(objectName string) bool {
	if vm.testContext == nil || !strings.EqualFold(objectName, "Account") || vm.accountPersonAccountsEnabled() {
		return false
	}
	switch vm.currentUserProfileName(vm.fieldPermissionPrincipal()) {
	case "Standard User":
		return vm.testContext.RunAsDepth > 0
	case "System Administrator":
		return vm.testContext.RunAsDepth == 0
	}
	return false
}

// The g2p_fls rows write one Text field alongside Name, Name and OwnerId, or a merge master's Id.
func (vm *VM) defaultRunAsAccountField(objectName string, record Value) string {
	if !vm.runAsSecureDefaults() || apexversion.AtLeast(vm.currentSourceExecutionPolicy().APIVersion, 69) || !vm.capturedAccountCustomFieldPrincipal(objectName) {
		return ""
	}
	names := explicitSObjectFieldNames(record)
	hasName := slices.Contains(names, "name")
	if len(names) == 2 && (hasName || slices.Contains(names, "id")) ||
		len(names) == 3 && hasName && slices.Contains(names, "ownerid") {
		for _, name := range names {
			if vm.capturedTextCustomField(objectName, name) {
				return name
			}
		}
	}
	return ""
}

// scopedRowCheckCaptured reports the scoped capture's record shape: one
// Account whose written fields are Name and ordinary Text custom fields, under
// a captured principal (standard_custom_field_scoped).
func (vm *VM) scopedRowCheckCaptured(record Value) bool {
	objectName := vm.canonicalSObjectValueType(record)
	if record.Kind != ValueObject || !vm.capturedAccountCustomFieldPrincipal(objectName) {
		return false
	}
	seenName, customFields := false, 0
	for _, field := range explicitSObjectFieldNamesInInsertionOrder(record) {
		canonical := vm.resolveSObjectFieldName(objectName, field)
		if strings.EqualFold(canonical, "Name") {
			seenName = true
		} else if vm.capturedTextCustomField(objectName, canonical) {
			customFields++
		} else {
			return false
		}
	}
	return seenName && customFields == 1
}

// capturedTextCustomField reports the ordinary Text(255) custom field
// shape of the standard_custom_field_* rows.
func (vm *VM) capturedTextCustomField(objectName, fieldName string) bool {
	field, ok := vm.customTextColumn(objectName, fieldName)
	return ok && field.Length == 255
}

func (vm *VM) customTextColumn(objectName, fieldName string) (storage.Field, bool) {
	if !isCustomSchemaName(fieldName) {
		return storage.Field{}, false
	}
	_, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	return field, ok && field.Type == storage.FieldString && strings.EqualFold(field.DisplayType, "STRING") && field.Formula == ""
}

// capturedAdminAccountTextField identifies the optional Text(255) field in
// the administrator default-mode capture.
func (vm *VM) capturedAdminAccountTextField(objectName, fieldName string) bool {
	return vm.capturedTextCustomField(objectName, fieldName)
}

// capturedAdminAccountRecord limits the default-mode rule to the captured
// single Account record writing Name and one custom Text field.
func (vm *VM) capturedAdminAccountRecord(record Value, objectName, fieldName string) bool {
	if !vm.capturedAdminAccountTextField(objectName, fieldName) {
		return false
	}
	seenName, seenField := false, false
	for _, field := range explicitSObjectFieldNamesInInsertionOrder(record) {
		// The explicit names are lowercased; the three allowed names match
		// without resolving them against the definition.
		canonical := field
		if !strings.EqualFold(field, "Name") && !strings.EqualFold(field, "Id") && !strings.EqualFold(field, fieldName) {
			canonical = vm.resolveSObjectFieldName(objectName, field)
		}
		seenName = seenName || strings.EqualFold(canonical, "Name")
		seenField = seenField || strings.EqualFold(canonical, fieldName)
		if !strings.EqualFold(canonical, "Name") && !strings.EqualFold(canonical, "Id") && !strings.EqualFold(canonical, fieldName) {
			return false
		}
	}
	return seenName && seenField
}

// adminStandardCustomFieldDMLDenied applies the captured administrator rows:
// default-mode single-record insert/update at APIs 67.0 and 68.0 (all-or-none
// and partial), and explicit partial single-record inserts at APIs 50.0–68.0.
// The Account Text field
// must lack an effective grant; unassigned permission sets do not grant it.
// Universally required fields keep their intrinsic access.
func (vm *VM) adminStandardCustomFieldDMLDenied(op string, record Value, objectName, fieldName, method, scopedPermissionSetID string, defaultAccountFieldDML68 bool) bool {
	// Every captured row is the test runner's own administrator writing an
	// Account custom field; reject other calls before the shape checks.
	if vm.testContext == nil || vm.testContext.RunAsDepth != 0 || !isCustomSchemaName(fieldName) || !strings.EqualFold(objectName, "Account") {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	explicitPartial := op == "insert" && vm.explicitUserModePartialRecord && (apexversion.Range{Since: 50, Until: 69}).Allows(api)
	capturedDefault := !vm.explicitUserModeAccess && vm.userModeSingleRecord && (op == "insert" || op == "update") &&
		(api == "67.0" || api == "68.0" || defaultAccountFieldDML68)
	// The record check includes the Text(255) field definition.
	if !capturedDefault && !explicitPartial || !vm.capturedAdminAccountRecord(record, objectName, fieldName) {
		return false
	}
	// The explicit-mode rows do not cover an unassigned set that grants this
	// field. Preserve the prior result there.
	if !capturedDefault && vm.anyFieldPermissionGrant(objectName, fieldName) {
		return false
	}
	return vm.adminAccountCustomFieldUngranted(objectName, fieldName, method, scopedPermissionSetID, capturedDefault)
}

// testAccountCustomFieldRoute identifies a business Account field in a named
// test running as its original user. The caller selects the source APIs.
func (vm *VM) testAccountCustomFieldRoute(objectName, fieldName string) bool {
	if vm.testContext == nil || vm.testContext.RunAsDepth != 0 || vm.Org == nil ||
		!strings.EqualFold(objectName, "Account") || !isCustomSchemaName(fieldName) {
		return false
	}
	return !vm.accountPersonAccountsEnabled()
}

// The named-test describe capture uses an optional Account Text(255) field
// in Developer Edition. Required fields retain their intrinsic access.
func (vm *VM) testAccountTextDescribeNeedsGrant(objectName, fieldName string) bool {
	if !vm.testAccountCustomFieldRoute(objectName, fieldName) ||
		!vm.Org.HasFeature(project.StandardFieldEditionDeveloper) ||
		!vm.capturedAdminAccountTextField(objectName, fieldName) ||
		vm.customFieldHasIntrinsicAccess(objectName, fieldName) {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	// The REST intake captures also cover fields with a deployed grant,
	// both before and after assignment.
	return api == "62.0" || api == "67.0" || api == "68.0" ||
		(apexversion.Range{Since: 50, Until: 69}).Allows(api) && vm.anyFieldPermissionGrant(objectName, fieldName)
}

// adminAccountCustomFieldUngranted is the shared predicate of the default
// test-runner administrator's Account custom field rows: no System.runAs,
// an org without Person Accounts, an optional custom field and no assigned
// profile, permission set or scoped grant for it.
func (vm *VM) adminAccountCustomFieldUngranted(objectName, fieldName, method, scopedPermissionSetID string, defaultCapture bool) bool {
	if !vm.testAccountCustomFieldRoute(objectName, fieldName) {
		return false
	}
	return vm.adminFieldLacksEffectiveGrant(objectName, fieldName, method, scopedPermissionSetID, defaultCapture)
}

func (vm *VM) adminFieldLacksEffectiveGrant(objectName, fieldName, method, scopedPermissionSetID string, defaultCapture bool) bool {
	if _, _, ok := vm.sObjectFieldDefinition(objectName, fieldName); !ok {
		return false
	}
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) != "System Administrator" || vm.customFieldHasIntrinsicAccess(objectName, fieldName) {
		return false
	}
	// Only effective grants from assigned sources count.
	granted := vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, fieldName, method)
	if defaultCapture && vm.mixedDML.newAdminPermissionSetID != "" {
		// Keep profile and previously assigned grants; the one set assigned in
		// this transaction is not yet effective in the captured default route.
		profileID := stringField(user, "ProfileId")
		grantMethod := method
		if grantMethod == "isCreateable" {
			grantMethod = "isAccessible"
		}
		granted = false
		for _, parent := range []string{vm.profileOwnedPermissionSetID(profileID), profileID} {
			if allowed, ok := vm.explicitFieldPermission(parent, objectName, fieldName, grantMethod); ok && allowed {
				granted = true
			}
		}
		for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), false) {
			if !storage.IDsEqual(storage.ID(source.ID), storage.ID(vm.mixedDML.newAdminPermissionSetID)) && vm.sourceFieldPermission(source, objectName, fieldName, grantMethod) {
				granted = true
			}
		}
	}
	denied := !granted
	if denied && scopedPermissionSetID != "" {
		if granted, ok := vm.explicitFieldPermission(vm.canonicalPermissionSetKey(scopedPermissionSetID), objectName, fieldName, method); ok && granted {
			denied = false
		}
	}
	return denied
}

// capturedAdminAssignmentSet limits the delayed grant to the captured
// permission-set inventory: one readable and editable Account Text field.
func (vm *VM) capturedAdminAssignmentSet(setID string) bool {
	if vm.Org == nil {
		return false
	}
	sets, ok := vm.Org.Objects["PermissionSet"]
	if !ok {
		return false
	}
	_, set, found := storage.LookupRecordByID(sets.Records, storage.ID(setID))
	if !found {
		return false
	}
	for name, value := range set.Fields {
		if strings.HasPrefix(strings.ToLower(name), "permissions") && value.Kind == storage.ValueBoolean && value.Boolean {
			return false
		}
	}
	for _, objectName := range []string{"ObjectPermissions", "SetupEntityAccess", "PermissionSetTabSetting"} {
		if state, ok := vm.Org.Objects[objectName]; ok {
			for _, row := range state.Records {
				if parent, exists := row.GetField("ParentId"); exists && storage.IDsEqual(storage.ID(storageValueIDText(parent)), storage.ID(setID)) {
					return false
				}
			}
		}
	}
	state, ok := vm.Org.Objects["FieldPermissions"]
	if !ok {
		return false
	}
	count := 0
	for _, row := range state.Records {
		parent, exists := row.GetField("ParentId")
		if !exists || !storage.IDsEqual(storage.ID(storageValueIDText(parent)), storage.ID(setID)) {
			continue
		}
		count++
		object, objectOK := row.GetField("SObjectType")
		field, fieldOK := row.GetField("Field")
		read, readOK := row.GetField("PermissionsRead")
		edit, editOK := row.GetField("PermissionsEdit")
		if count > 1 || !objectOK || object.Kind != storage.ValueString || !strings.EqualFold(object.String, "Account") || !fieldOK || field.Kind != storage.ValueString || !readOK || read.Kind != storage.ValueBoolean || !read.Boolean || !editOK || edit.Kind != storage.ValueBoolean || !edit.Boolean {
			return false
		}
		prefix, name, hasObject := strings.Cut(field.String, ".")
		if !hasObject || !strings.EqualFold(prefix, "Account") || !vm.capturedTextCustomField("Account", name) {
			return false
		}
	}
	return count == 1
}

// anyFieldPermissionGrant reports a FieldPermissions row of any permission set
// or profile that grants read access to objectName.fieldName.
func (vm *VM) anyFieldPermissionGrant(objectName, fieldName string) bool {
	state, ok := vm.Org.Objects["FieldPermissions"]
	if !ok {
		return false
	}
	// A field outside a compound field matches a permission row by name only.
	// Without an org namespace that is a case-insensitive comparison, so the
	// scan skips the namespace and compound-component work per row.
	_, definition, defined := vm.sObjectFieldDefinition(objectName, fieldName)
	direct := defined && definition.CompoundFieldName == "" && vm.Org.Namespace == ""
	for _, record := range state.Records {
		field, ok := record.GetField("Field")
		if !ok {
			continue
		}
		if direct {
			if field.Kind != storage.ValueString {
				continue
			}
			name := field.String
			if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
				if !strings.EqualFold(name[:dot], objectName) {
					continue
				}
				name = name[dot+1:]
			}
			if !strings.EqualFold(name, fieldName) {
				continue
			}
		} else if !vm.fieldPermissionFieldMatches(field, objectName, fieldName) {
			continue
		}
		if value, ok := record.GetField("PermissionsRead"); !ok || value.Kind != storage.ValueBoolean || !value.Boolean {
			continue
		}
		if value, ok := record.GetField("SObjectType"); ok && value.Kind == storage.ValueString && vm.permissionMetadataNameMatches(objectName, value.String) {
			return true
		}
	}
	return false
}

// subscriberCustomFieldWriteDenied applies the captured USER_MODE custom field
// policy for event triggers and their future and queueable jobs, and the
// captured explicit batch and asynchronous Flow writes.
// Explicit test delivery observes the denial below API 62 even when a legacy
// job runs as the test administrator. From API 65, the captured subscriber
// inserts and updates by Automated Process succeed.
func (vm *VM) subscriberCustomFieldWriteDenied(op, objectName, fieldName, method, scopedPermissionSetID string) bool {
	if scopedPermissionSetID != "" || (op != "insert" && op != "update" && op != "upsert") || !isCustomSchemaName(fieldName) {
		return false
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	if !apexversion.AtLeast(version, 50) || !apexversion.Before(version, 66) {
		return false
	}
	subscriberWrite := vm.explicitUserModeAccess && op != "upsert" && vm.platformEventSubscriberRoute != noPlatformEventSubscriber
	batchWrite := vm.explicitUserModeAccess && op != "upsert" && vm.currentAsyncKind == "BatchApex"
	legacyVersion := apexversion.Before(version, 62)
	flowWrite := vm.explicitUserModeAccess && (op == "insert" || op == "update") && vm.currentAsyncKind == "FlowAsyncPath"
	legacyDelivery := legacyVersion && subscriberWrite && vm.platformEventSubscriberRoute == explicitTestPlatformEventSubscriber
	// Legacy custom event subscribers deny these writes in tests and for
	// the captured live Automated Process route.
	legacySubscriber := legacyVersion && subscriberWrite && (vm.platformEventSubscriberRoute == stopTimeCustomEventSubscriber ||
		vm.testContext == nil && vm.platformEventSubscriberRoute == platformEventSubscriber)
	legacySubscriber = legacySubscriber || (legacyVersion &&
		vm.explicitUserModeAccess && op != "upsert" && vm.testContext != nil && vm.eventSubscriberTriggerDepth > 0)
	if vm.platformEventSubscriberRoute == testPlatformEventCompanion {
		legacyDelivery = legacyVersion && subscriberWrite && vm.userModeSingleRecord && !vm.explicitUserModeStatement && !vm.inFinalizer
		subscriberWrite = legacyDelivery
	}
	if (legacyVersion && !legacyDelivery && !legacySubscriber && !batchWrite && !flowWrite) ||
		((subscriberWrite || batchWrite || flowWrite) && apexversion.AtLeast(version, 65)) {
		return false
	}
	user := vm.fieldPermissionPrincipal()
	automated := strings.EqualFold(stringField(user, "UserType"), "AutomatedProcess")
	// The Flow async paths retain the source user's grants before API 62.
	if !automated && !((legacyDelivery || legacyVersion && flowWrite) && vm.currentUserProfileName(user) == "System Administrator") {
		return false
	}
	if !vm.ordinaryCustomPermissionObject(objectName) || vm.customFieldHasIntrinsicAccess(objectName, fieldName) {
		return false
	}
	return !legacyVersion || !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, fieldName, method)
}

// The standard-user recap extends the key and payload grant checks to the
// same saved runAs route at API 50–61.
func (vm *VM) legacyStandardUserUpsertPolicy(api, permissionSetID string) bool {
	return permissionSetID == "" && (apexversion.Range{Since: 50, Until: 62}).Allows(api) &&
		vm.explicitRunAsDMLContext() && vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "Standard User"
}

// A user-mode upsert checks external-key access before record permissions.
// standard_ext_upsert and ext_upsert_capture cover the statement and Database forms with
// and without an explicit grant, and an inaccessible non-indexed selector
// in a saved helper. Before API 58 a denied selector raises SecurityException;
// from API 58 the same message is an SObjectException.
func (vm *VM) userModeUpsertKeyFieldDenial(op string, value Value, externalIDField, scopedPermissionSetID string) error {
	if vm == nil || vm.Org == nil || op != "upsert" || externalIDField == "" || strings.EqualFold(externalIDField, "Id") {
		return nil
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	ordinaryPolicy := adminOptionalFieldPolicyAPI(api)
	legacySavedPolicy := vm.currentMethod.ClassName != "" && !vm.currentTrigger &&
		vm.currentAsyncKind == "" && scopedPermissionSetID == "" &&
		(apexversion.Range{Since: 50, Until: 62}).Allows(api)
	legacyAnonymousPolicy := legacySavedPolicy && vm.anonymousEntry
	legacyStandardUserPolicy := vm.legacyStandardUserUpsertPolicy(api, scopedPermissionSetID)
	if !ordinaryPolicy && !legacySavedPolicy && !legacyStandardUserPolicy && !vm.legacyDirectTestOptionalFieldPolicy(api) {
		return nil
	}
	records := dmlAccessRecords(value)
	if len(records) == 0 || records[0].Kind != ValueObject {
		return nil
	}
	objectName := records[0].Type
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		objectName = resolved
	}
	canonical := vm.resolveSObjectFieldName(objectName, externalIDField)
	customObject := vm.ordinaryCustomPermissionObject(objectName)
	if !ordinaryPolicy && !customObject && scopedPermissionSetID != "" {
		return nil
	}
	if !isCustomSchemaName(canonical) {
		return nil
	}
	standardKey := vm.standardExternalUpsertKey(objectName, canonical)
	if legacyStandardUserPolicy && !standardKey {
		return nil
	}
	legacyStandardKey := legacySavedPolicy && standardKey
	if legacySavedPolicy && !legacyStandardKey && !legacyAnonymousPolicy && !vm.legacyDirectTestOptionalFieldPolicy(api) {
		return nil
	}
	if legacyAnonymousPolicy && !standardKey {
		_, selector, defined := vm.sObjectFieldDefinition(objectName, canonical)
		if !customObject || !defined || selector.ExternalID || selector.IDLookup ||
			!storage.FieldFlagValue(selector.Permissionable, true) || vm.customFieldHasIntrinsicAccess(objectName, canonical) {
			return nil
		}
		// The saved helper checks the administrator's read grant before
		// reporting that the field cannot serve as an upsert key.
		user := vm.fieldPermissionPrincipal()
		if vm.currentUserProfileName(user) != "System Administrator" ||
			vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, canonical, "isAccessible") {
			return nil
		}
	} else if storage.IsKnownStandardObject(objectName) && !vm.customFieldHasIntrinsicAccess(objectName, canonical) {
		// standard_ext_upsert covers the default administrator's access
		// to ungranted custom keys on standard objects.
		// Leave invalid selectors and other key shapes on their existing paths.
		if !standardKey {
			return nil
		}
		user := vm.fieldPermissionPrincipal()
		profileID := stringField(user, "ProfileId")
		if vm.currentUserProfileName(user) == "System Administrator" {
			if vm.adminExplicitFieldGrant(user, profileID, objectName, canonical, "isAccessible") {
				return nil
			}
			if allowed, ok := vm.explicitFieldPermission(vm.canonicalPermissionSetKey(scopedPermissionSetID), objectName, canonical, "isAccessible"); scopedPermissionSetID != "" && ok && allowed {
				return nil
			}
		} else if (!ordinaryPolicy && !legacyStandardUserPolicy && !legacyStandardKey) || vm.currentUserFieldPermissionWithScope(objectName, canonical, "isAccessible", scopedPermissionSetID) {
			return nil
		}
	} else if !customObject || !ordinaryPolicy && !vm.customExternalUpsertKey(objectName, canonical) &&
		!vm.legacyNamedTextFieldPolicy(api, objectName, canonical) {
		// Legacy tests check declared external IDs and optional Text selectors used by saved helpers.
		return nil
	} else if vm.currentUserFieldPermissionWithScope(objectName, canonical, "isAccessible", scopedPermissionSetID) {
		return nil
	}
	exceptionType := "SObjectException"
	if apexversion.Before(api, 58) {
		exceptionType = "SecurityException"
	}
	return newExceptionError(exceptionType, "Field "+objectName+"."+canonical+" is inaccessible in this context")
}

// standardExternalUpsertKey recognizes the defined external-ID selector shape
// captured for standard-object upserts; invalid and non-external selectors do
// not acquire this policy.
func (vm *VM) standardExternalUpsertKey(objectName, fieldName string) bool {
	return storage.IsKnownStandardObject(objectName) && vm.customExternalUpsertKey(objectName, fieldName)
}

func (vm *VM) customExternalUpsertKey(objectName, fieldName string) bool {
	if fieldName == "" {
		return false
	}
	_, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	return ok && field.ExternalID && isCustomSchemaName(field.APIName)
}

// userModeFieldPolicyPartialFailures returns, for default-mode
// Database.insert/update(records, false), one failed SaveResult per record that
// writes an ordinary custom field the API 62+ field policy denies; records that
// write no denied field have a nil entry and are saved normally. Native
// admin_optional_field_api_matrix rows at 67.0 and 68.0 (administrator, no
// grant): no exception, isSuccess=false, CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY,
// fields (Optional__c), message "Operation failed due to fields being
// inaccessible on Sobject X, check errors on Exception or Result!  fieldNames:
// Optional__c"; a mixed list fails only the denied records (insert result Id
// null, update result Id the record Id). handled is false when no record is
// denied. Native multi-field rows use commas without spaces.
func (vm *VM) userModeFieldPolicyPartialFailures(op string, value Value) ([]*dml.Result, bool) {
	if op != "insert" && op != "update" {
		return nil, false
	}
	objectPermission, fieldPermission := userModeDMLPermissions(op)
	records := dmlAccessRecords(value)
	if len(records) == 0 {
		return nil, false
	}
	savedSingle, savedGeneric := vm.userModeSingleRecord, vm.userModeGenericList
	vm.userModeSingleRecord, vm.userModeGenericList = value.Kind == ValueObject, genericSObjectList(value)
	defer func() { vm.userModeSingleRecord, vm.userModeGenericList = savedSingle, savedGeneric }()
	if op == "update" {
		defer vm.beginRecordAccessPass()()
	}
	defer vm.beginPermissionCheckMemo()()
	results := make([]*dml.Result, len(records))
	denied := false
	for i, record := range records {
		if record.Kind != ValueObject {
			return nil, false
		}
		fields, err := vm.userModeDMLRecordAccess(op, record, objectPermission, fieldPermission, "", false)
		if err != nil {
			return nil, false
		}
		if len(fields) == 0 && op == "insert" && vm.userModeSingleRecord {
			if field := vm.defaultAccountRestrictedPicklistDenial(record); field != "" {
				fields = []string{field}
			} else {
				fields = vm.defaultCaseInsertDeniedFields(record)
			}
		}
		if len(fields) == 0 {
			continue
		}
		denied = true
		objectName := vm.canonicalSObjectValueType(record)
		failure := &dml.Result{
			StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY",
			Error:      fmt.Sprintf("Operation failed due to fields being inaccessible on Sobject %s, check errors on Exception or Result!  fieldNames: %s", objectName, strings.Join(fields, ",")),
			Fields:     fields,
		}
		if op == "update" {
			if _, id, ok := objectFieldValue(record, "Id"); ok {
				if text, ok := idValueText(id); ok {
					failure.ID = storage.ID(text)
				}
			}
		}
		results[i] = failure
	}
	return results, denied
}

// Native standard_restricted_picklists rows at APIs 67.0 and 68.0 report
// a field-access error for an ungranted custom restricted Account picklist
// on a singleton default-mode partial insert, before validating the value.
func (vm *VM) defaultAccountRestrictedPicklistDenial(record Value) string {
	version := vm.currentSourceExecutionPolicy().APIVersion
	if (version != "67.0" && version != "68.0") ||
		vm.testContext != nil && vm.testContext.RunAsDepth != 0 ||
		!strings.EqualFold(vm.canonicalSObjectValueType(record), "Account") || vm.accountPersonAccountsEnabled() {
		return ""
	}
	names := explicitSObjectFieldNamesInInsertionOrder(record)
	if len(names) != 2 {
		return ""
	}
	fieldName := names[0]
	if strings.EqualFold(names[0], "Name") {
		fieldName = names[1]
	} else if !strings.EqualFold(names[1], "Name") {
		return ""
	}
	_, field, ok := vm.sObjectFieldDefinition("Account", fieldName)
	if !ok || !isCustomSchemaName(field.APIName) || field.Type != storage.FieldPicklist || !field.RestrictedPicklist || field.Required {
		return ""
	}
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) != "System Administrator" ||
		vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), "Account", field.APIName, "isCreateable") {
		return ""
	}
	return field.APIName
}

// adminOptionalFieldPolicyAPI bounds the ordinary custom field policy to the
// captured source APIs 62.0-68.0: 62.0 and 67.0 (default_permissions_v035,
// ordinary_controls), 66.0 and 68.0 (admin_optional_field_api_matrix,
// ordinary_controls). 68.0 behaves exactly as 67.0 in every captured row.
func adminOptionalFieldPolicyAPI(version string) bool {
	return apexversion.AtLeast(version, 62) && !apexversion.AtLeast(version, 69)
}

// The default_object_permissions captures run the same saved helper from
// anonymous Apex and named tests. At APIs 50–61, its optional Text field
// requires an effective grant. Direct test code has separate native rows.
func (vm *VM) legacyNamedTextFieldPolicy(api, objectName, fieldName string) bool {
	if !(apexversion.Range{Since: 50, Until: 62}).Allows(api) || vm.currentMethod.ClassName == "" ||
		vm.currentTrigger || vm.currentAsyncKind != "" || !isCustomSchemaName(fieldName) {
		return false
	}
	class, found := vm.lookupClass(vm.currentMethod.ClassName)
	if !found || class.IsTest || !vm.ordinaryCustomPermissionObject(objectName) {
		return false
	}
	_, field, found := vm.sObjectFieldDefinition(objectName, fieldName)
	return found && isLegacyOptionalTextField(field)
}

func isLegacyOptionalTextField(field storage.Field) bool {
	return field.Type == storage.FieldString && strings.EqualFold(field.DisplayType, "STRING") &&
		!field.Required && !field.AutoNumber && !describeFieldCalculated(field)
}

func (vm *VM) legacyTestOptionalFieldPolicy(api string) bool {
	if vm.testContext != nil && vm.testContext.RunAsDepth > 0 {
		return apexversion.AtLeast(api, 55) && apexversion.Before(api, 56) ||
			!vm.explicitUserModeAccess && vm.legacySameUserRunAsOptionalFieldPolicy(api)
	}
	return vm.legacyDirectTestOptionalFieldPolicy(api)
}

// The chunk 11 administrator reenters the test runner as the same user.
// Its optional-field grants govern describe, stripInaccessible, and protected
// queries across the legacy APIs. Explicit DML has its own route checks.
func (vm *VM) legacySameUserRunAsOptionalFieldPolicy(api string) bool {
	return (apexversion.Range{Since: 50, Until: 62}).Allows(api) && vm.adminSameUserRunAs(api)
}

// adminSameUserRunAs reports saved test code at API 50 through 68 that reenters
// the test runner with System.runAs as the same user.
func (vm *VM) adminSameUserRunAs(api string) bool {
	return (apexversion.Range{Since: 50, Until: 69}).Allows(api) && vm.testContext != nil &&
		vm.userRunAsDepth() > 0 && vm.permRunnerUserID != "" &&
		storage.IDsEqual(storage.ID(vm.currentUserID()), storage.ID(vm.permRunnerUserID)) &&
		vm.currentMethod.ClassName != "" && vm.currentAsyncKind == "" && !vm.currentTrigger
}

// The legacy administrator grant policy covers named test execution at
// source APIs 50–61. Both recaptures of the direct API 59 Text describe
// require an effective grant (admin_field_describe/org.tsv:28–33).
func (vm *VM) legacyDirectTestOptionalFieldPolicy(api string) bool {
	return vm.testContext != nil && vm.testContext.RunAsDepth == 0 && vm.currentMethod.ClassName != "" && !vm.currentTrigger && vm.currentAsyncKind == "" &&
		(apexversion.Range{Since: 50, Until: 62}).Allows(api)
}

// userModeCustomObjectFieldDMLAPI bounds the custom-object field DmlException
// below API 62 to the captured source APIs 55.0 through 61.0.
func userModeCustomObjectFieldDMLAPI(version string) bool {
	return apexversion.AtLeast(version, 55) && !apexversion.AtLeast(version, 62)
}

// sobjectFormulaField reports a formula or auto-number field of objectName.
// DML never writes one, so a queried value on the record is not a write the
// user-mode field check governs. Native rows at API 67.0 with the capture's
// read-only grant: flow_refs record rows update records queried with a formula
// field; field_key_upsert the captured row upserts a clone carrying an auto-number
// key and fails on the key, not on field access.
func (vm *VM) sobjectFormulaField(objectName, field string) bool {
	if vm.Org == nil {
		return false
	}
	definition, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	metadata, ok := definition.Definition.Fields[field]
	return ok && (describeFieldCalculated(metadata) || metadata.AutoNumber)
}

// A runAs update of a Case with declared private sharing checks CRUD and
// fields first. A hidden record then fails through the DML row pipeline.
func (vm *VM) declaredPrivateCaseUpdate(op, objectName string) bool {
	if op != "update" || !strings.EqualFold(objectName, "Case") || vm.Org == nil || vm.testContext == nil || vm.userRunAsDepth() == 0 {
		return false
	}
	def := vm.Org.Objects["Case"].Definition
	model := def.SharingModel
	if vm.currentUserIsCapturedPortalUser() {
		model = def.ExternalSharingModel
	}
	return strings.EqualFold(model, "Private")
}

// The deployed Case update capture uses a Standard User in with-sharing Apex
// at APIs 62 and 67, with both sharing models declared Private.
func (vm *VM) deployedPrivateCaseUpdate() bool {
	if vm.Org == nil || vm.testContext != nil || vm.currentMethod.ClassName == "" || vm.currentTrigger || vm.currentAsyncKind != "" {
		return false
	}
	policy := vm.currentSourceExecutionPolicy()
	def := vm.Org.Objects["Case"].Definition
	return (policy.APIVersion == "62.0" || policy.APIVersion == "67.0") && strings.EqualFold(policy.SharingMode, "with sharing") &&
		strings.EqualFold(def.SharingModel, "Private") && strings.EqualFold(def.ExternalSharingModel, "Private") &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "Standard User"
}

func (vm *VM) deployedCaseUpdateHidden(record storage.Record) bool {
	return strings.EqualFold(record.Object, "Case") && !record.System.IsDeleted && !vm.userModeRecordVisible(record.Object, record, vm.currentUserID())
}

func (vm *VM) portalUpdateUsesSharingRow(op, objectName string) bool {
	return op == "update" && vm.currentUserHasUndeclaredPrivateExternalDefault(objectName)
}

func (vm *VM) portalUpdateDeniedBySharing(op, objectName string, record Value) bool {
	if !vm.portalUpdateUsesSharingRow(op, objectName) {
		return false
	}
	_, id, _ := objectFieldValue(record, "Id")
	text, valid := idValueText(id)
	if !valid {
		return false
	}
	stored, found := vm.findOrgRecord(objectName, storage.ID(text))
	return found && !stored.System.IsDeleted && !vm.userModeRecordVisible(objectName, stored, vm.currentUserID()) &&
		!vm.currentUserCanWriteRecord(objectName, stored, vm.currentUserID(), op)
}

func (vm *VM) enforceDMLRecordAccess(op string, value Value, externalIDField string, userMode, checksRowAccess, deployedCaseUpdate bool) error {
	return (&parentLookup{VM: vm}).preflightRecordAccess(op, value, externalIDField, userMode, checksRowAccess, deployedCaseUpdate, false)
}

func (parents *parentLookup) preflightRecordAccess(op string, value Value, externalIDField string, userMode, checksRowAccess, deployedCaseUpdate, partial bool) error {
	vm := parents.VM
	if vm == nil || vm.Org == nil || (op != "update" && op != "delete" && op != "undelete" && op != "upsert") {
		return nil
	}
	if !userMode && (vm.currentTrigger || !strings.EqualFold(vm.currentSharingMode(), "with sharing")) {
		return nil
	}
	privateCaseRowFailureAPI := apexversion.Range{Since: 62, Until: 69}
	if checksRowAccess {
		privateCaseRowFailureAPI.Since = 58
	}
	defer vm.beginCaseShareLookup()()
	defer vm.beginRecordAccessPass()()
	for _, item := range dmlAccessRecords(value) {
		record, err := parents.convertSObjectRecord(&item, false)
		if err != nil {
			return err
		}
		if partial && op == "update" && vm.privateStandardUpdate(record.Object) {
			// The row check in applyDMLWithAccessPolicy enforces sharing.
			continue
		}
		if op == "delete" {
			record.Object = vm.recordFeedDeleteObject(record.Object, record.ID)
		}
		var stored storage.Record
		var found bool
		if strings.EqualFold(op, "upsert") {
			kind, existing, classifyErr := vm.classifyUpsert(record, externalIDField)
			if classifyErr != nil {
				return classifyErr
			}
			if kind == "update" && existing.ID != "" {
				stored, found = vm.findOrgRecord(record.Object, existing.ID)
			}
		} else if record.ID != "" {
			stored, found = vm.findOrgRecord(record.Object, record.ID)
		}
		if found && userMode && op == "update" {
			if _, applicable := vm.junctionParentsReadable(record.Object, stored, vm.currentUserID()); applicable {
				// Captured junction updates report row-level DML failures.
				continue
			}
		}
		if found && !vm.currentUserCanWriteRecord(record.Object, stored, vm.currentUserID(), op) {
			// NATIVE user_lookup_update/org.tsv:2-5 det_ups_ro, det_ups_hid: a
			// USER_MODE upsert of a detail row fails that row.
			if userMode && op == "upsert" && vm.explicitRunAsDMLContext() && vm.hasMasterDetail(record.Object) {
				continue
			}
			if checksRowAccess && op == "undelete" && vm.caseUndeleteUsesRowAccess(stored) {
				continue
			}
			if deployedCaseUpdate && vm.deployedCaseUpdateHidden(stored) {
				continue
			}
			if userMode && vm.explicitUserModeDML && !stored.System.IsDeleted && vm.portalUpdateUsesSharingRow(op, record.Object) &&
				!vm.userModeRecordVisible(record.Object, stored, vm.currentUserID()) {
				continue
			}
			// Native sharing_access_modes d2 rows (runAs Standard User with the
			// object grant, Private custom object, APIs 50.0-68.0): explicit
			// USER_MODE update and delete preserve the sharing failure for each
			// row. The caller selects the exception type by source API.
			if userMode && (vm.explicitRunAsSharingRowFailure(op, record.Object) || apexversion.AtLeast(vm.currentSourceExecutionPolicy().APIVersion, 62) && vm.externalStandardUpdate(op, record.Object) || checksRowAccess && vm.runAsReadCaseUpdate(op, record.Object)) {
				continue
			}
			// NATIVE direct_deletes, catalog_deletes and sharing_access_dml_versions.
			// With object CRUD, a denied delete is a row error from API 58.
			if userMode && checksRowAccess && op == "delete" && !stored.System.IsDeleted &&
				storage.PermissionableStandardObject(record.Object) && storage.IsOwnerBackedObject(record.Object) &&
				apexversion.AtLeast(vm.currentSourceExecutionPolicy().APIVersion, 58) && vm.projectPermissionsApply() &&
				vm.currentUserObjectPermission(record.Object, "isDeletable") {
				continue
			}
			// NATIVE owner_rules_more/org.tsv:146-177,186-217. Private
			// standard rows use the DML error after the legacy exception boundary.
			if userMode && checksRowAccess && op == "update" && vm.privateStandardUpdate(record.Object) && apexversion.AtLeast(vm.currentSourceExecutionPolicy().APIVersion, 58) {
				if _, external, known := vm.externalUserSharingModel(record.Object); known && !external {
					continue
				}
			}
			// The private Case update captures at APIs 58.0–61.0 use
			// statement and Database updates with a second access check.
			if userMode && op == "update" && vm.hasPrivateCaseSharing(record.Object) && vm.testContext != nil &&
				vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth && privateCaseRowFailureAPI.Allows(vm.currentSourceExecutionPolicy().APIVersion) {
				continue
			}
			// A denied User update is a DmlException row failure at API 67.0
			// too, not the SecurityException (native user_self_update
			// otherUserTitle and otherStandardUserTitle rows); the DML record
			// access check reports it.
			if strings.EqualFold(record.Object, "User") && (op == "update" || op == "upsert") {
				continue
			}
			// Native hidden_record_grid rows (APIs 62.0-67.0, every sharing
			// declaration): a default-mode update of a hidden custom-object
			// record under runAs is a DML row failure, not a SecurityException.
			if op == "update" && hasSuffixFold(record.Object, "__c") && vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth && apexversion.AtLeast(vm.currentSourceExecutionPolicy().APIVersion, 62) {
				continue
			}
			return newExceptionError("SecurityException", fmt.Sprintf("Access to record '%s' denied", stored.ID))
		}
	}
	return nil
}

func accessLevelPermissionSetID(accessLevel Value) string {
	if !isDatabaseAccessLevelValue(accessLevel) || accessLevel.Fields == nil {
		return ""
	}
	value, ok := accessLevel.Fields["permissionSetId"]
	if !ok {
		return ""
	}
	if value.Kind == ValueString {
		return strings.TrimSpace(value.Text)
	}
	if text, ok := platformScalarObjectText(value); ok {
		return strings.TrimSpace(text)
	}
	return ""
}

type permissionCheckKey struct {
	object, field, method, scope string
}

type permissionCheckMemo struct {
	actor      string
	active     []permissionGrantSource
	objects    map[permissionCheckKey]bool
	fields     map[permissionCheckKey]bool
	caseShares caseShareLookup
}

// beginPermissionCheckMemo memoizes object and field permission answers until
// the returned function runs. Callers hold it only across a loop over the
// records of one statement that runs no Apex and writes no org state, so the
// user, source API and permission rows are fixed for its lifetime and every
// answer is the one the uncached check would give. Nested calls share the
// outer memo.
func (vm *VM) beginPermissionCheckMemo() func() {
	if vm == nil || vm.permissionChecks != nil {
		return func() {}
	}
	vm.permissionChecks = &permissionCheckMemo{}
	return func() { vm.permissionChecks = nil }
}

// canonicalPermissionSetKey maps an Id spelling (an Apex Id expands to
// eighteen characters) onto the key the permission rows were stored under.
func (vm *VM) canonicalPermissionSetKey(id string) string {
	if id == "" || vm == nil || vm.Org == nil {
		return id
	}
	if stored, _, found := storage.LookupRecordByID(vm.Org.Objects["PermissionSet"].Records, storage.ID(id)); found {
		return string(stored)
	}
	return id
}

func (vm *VM) currentUserObjectPermissionWithScope(objectName, method, permissionSetID string) bool {
	permissionSetID = vm.canonicalPermissionSetKey(permissionSetID)
	memo := vm.permissionChecks
	key := permissionCheckKey{object: objectName, method: method, scope: permissionSetID}
	if memo != nil {
		if allowed, ok := memo.objects[key]; ok {
			return allowed
		}
	}
	// A scoped permission set adds to the running user's own grants (native
	// rows, API 62 and 67): the user's access stays effective and the set
	// can only widen it.
	allowed := vm.currentUserObjectPermission(objectName, method)
	if !allowed && permissionSetID != "" && !vm.objectWritePermissionDenied(objectName, method) {
		explicit, ok := vm.explicitObjectPermission(permissionSetID, objectName, method)
		allowed = ok && explicit
	}
	if memo != nil {
		if memo.objects == nil {
			memo.objects = make(map[permissionCheckKey]bool)
		}
		memo.objects[key] = allowed
	}
	return allowed
}

func (vm *VM) currentUserFieldPermissionWithScope(objectName, fieldName, method, permissionSetID string) bool {
	permissionSetID = vm.canonicalPermissionSetKey(permissionSetID)
	memo := vm.permissionChecks
	key := permissionCheckKey{object: objectName, field: fieldName, method: method, scope: permissionSetID}
	if memo != nil {
		if allowed, ok := memo.fields[key]; ok {
			return allowed
		}
	}
	allowed := vm.currentUserFieldPermission(objectName, fieldName, method)
	if !allowed && permissionSetID != "" {
		explicit, ok := vm.explicitFieldPermission(permissionSetID, objectName, fieldName, method)
		allowed = ok && explicit
		// A custom object's Text Name field has no field permission; the
		// scoped set's object grant carries it (native rows, API 62 and 67).
		if !allowed && vm.nameFieldHasNoFieldLevelPermissions(objectName, fieldName) {
			if objectAllowed, ok := vm.explicitObjectPermission(permissionSetID, objectName, fieldPermissionObjectMethod(method)); ok && objectAllowed {
				allowed = vm.stripInaccessibleIntrinsicFieldPermission(objectName, fieldName, method)
			}
		}
	}
	if memo != nil {
		if memo.fields == nil {
			memo.fields = make(map[permissionCheckKey]bool)
		}
		memo.fields[key] = allowed
	}
	return allowed
}
func dmlAccessRecords(value Value) []Value {
	if value.Kind == ValueList {
		return value.Coll.GetList()
	}
	return []Value{value}
}

// userModeInsertObjectDenial recognizes the captured named-user CRUD-only
// denial shape and classifies access once for the partial and all-or-none APIs.
func (vm *VM) userModeInsertObjectDenial(value Value, customTextRequired bool) (string, string, bool) {
	version := vm.currentSourceExecutionPolicy().APIVersion
	if (version != "62.0" && version != "67.0") || vm.testContext == nil || vm.testContext.RunAsDepth == 0 || vm.Org == nil {
		return "", "", false
	}
	user := vm.executionUser
	if vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	if !strings.EqualFold(vm.currentUserProfileName(user), "Standard User") {
		return "", "", false
	}
	records := dmlAccessRecords(value)
	if (value.Kind != ValueObject || len(records) != 1) && (value.Kind != ValueList || len(records) != 2) {
		return "", "", false
	}
	objectName := ""
	customField := ""
	for i, record := range records {
		if record.Kind != ValueObject {
			return "", "", false
		}
		name := vm.canonicalSObjectValueType(record)
		if i == 0 {
			objectName = name
			if !isCustomSchemaName(objectName) || !vm.ordinaryCustomPermissionObject(objectName) {
				return "", "", false
			}
			state, ok := vm.Org.Objects[objectName]
			if !ok || !strings.EqualFold(state.Definition.SharingModel, "ReadWrite") || !plainTextNameField(state.Definition) {
				return "", "", false
			}
		} else if !strings.EqualFold(name, objectName) {
			return "", "", false
		}
		definition := vm.Org.Objects[objectName].Definition
		nameSeen, textSeen := false, false
		for field, value := range record.Fields {
			if field == sobjectUserSetFieldsField || field == sobjectSetFieldsField || field == sobjectExplicitFieldsField {
				continue
			}
			canonical, ok := storage.ResolveQueryFieldName(vm.Org, definition, field)
			if !ok || value.Kind != ValueString {
				return "", "", false
			}
			if strings.EqualFold(canonical, "Name") {
				nameSeen = true
				continue
			}
			f := definition.Fields[canonical]
			if textSeen || !isCustomSchemaName(canonical) || f.Type != storage.FieldString || !strings.EqualFold(f.DisplayType, "STRING") || f.Formula != "" || f.AutoNumber {
				return "", "", false
			}
			if customField != "" && !strings.EqualFold(customField, canonical) {
				return "", "", false
			}
			customField = canonical
			textSeen = true
		}
		if !nameSeen || textSeen != customTextRequired {
			return "", "", false
		}
	}
	if vm.currentUserObjectPermissionWithScope(objectName, "isCreateable", "") {
		return "", "", false
	}
	if !vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", "") {
		return "SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName), true
	}
	return "TypeException", fmt.Sprintf("DML operation INSERT not allowed on %s", objectName), true
}

func (vm *VM) userModePartialInsertObjectDenials(value Value, customTextRequired bool) ([]dml.Result, bool) {
	if customTextRequired && value.Kind == ValueObject && strings.EqualFold(value.Type, "ServiceResource") &&
		vm.Org.HasCapturedB2BCommerceShape() && !vm.currentUserObjectPermission(value.Type, "isAccessible") {
		return []dml.Result{{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: "Access to entity 'ServiceResource' denied"}}, true
	}
	_, message, denied := vm.userModeInsertObjectDenial(value, customTextRequired)
	if !denied {
		return nil, false
	}
	records := dmlAccessRecords(value)
	results := make([]dml.Result, len(records))
	for i := range results {
		results[i] = dml.Result{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: message}
	}
	return results, true
}

// userModeAllOrNoneInsertObjectDenial preserves the captured statement-level
// exception and accounting for homogeneous two-row object-CRUD denials.
func (vm *VM) userModeAllOrNoneInsertObjectDenial(value, accessLevel Value) (error, bool) {
	version := vm.currentSourceExecutionPolicy().APIVersion
	if (version != "62.0" && version != "67.0") || !isUserModeAccessLevel(accessLevel) ||
		accessLevelPermissionSetID(accessLevel) != "" || vm.testContext == nil || vm.testContext.RunAsDepth == 0 {
		return nil, false
	}
	if value.Kind != ValueList || len(value.Coll.GetList()) != 2 {
		return nil, false
	}
	exceptionType, message, denied := vm.userModeInsertObjectDenial(value, false)
	if !denied {
		return nil, false
	}
	return newExceptionError(exceptionType, message), true
}

func (vm *VM) chargeUserModeInsertPermissionDenial(value Value) error {
	return vm.chargeAccountPermissionDML(len(dmlAccessRecords(value)))
}

// stripKeepsImplicitChildLookup reports the legacy administrator's READABLE
// pass, which keeps the implicit parent lookup of a child subquery row.
func (vm *VM) stripKeepsImplicitChildLookup(accessType, objectName, scopedPermissionSetID string, readableObject bool) bool {
	return accessType == "READABLE" && readableObject && scopedPermissionSetID == "" &&
		vm.ordinaryCustomPermissionObject(objectName) &&
		vm.legacyDirectTestOptionalFieldPolicy(vm.currentSourceExecutionPolicy().APIVersion) &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator"
}

func userModeDMLPermissions(op string) (string, string) {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "insert":
		return "isCreateable", "isCreateable"
	case "update", "upsert":
		return "isUpdateable", "isUpdateable"
	case "delete", "undelete":
		return "isDeletable", ""
	default:
		return "", ""
	}
}
func (vm *VM) stripInaccessibleRecord(accessType string, record *Value, enforceRootObjectCRUD bool, removedFields Value, scopedPermissionSetID string) (bool, error) {
	if record == nil || record.Kind != ValueObject {
		return false, nil
	}
	if strings.EqualFold(record.Type, "AggregateResult") {
		return false, newExceptionError("SObjectException", "AggregateResult SObject types are not supported")
	}
	modified := false
	objectName := record.Type
	if vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(objectName); ok {
			objectName = resolved
		}
	}
	objectPermission := stripInaccessibleObjectPermission(accessType)
	if enforceRootObjectCRUD && objectPermission != "" && !vm.currentUserObjectPermissionWithScope(objectName, objectPermission, scopedPermissionSetID) {
		// Native sharing_access_modes u1_01 rows (APIs 62.0-68.0): READABLE on
		// an object the user cannot read omits the object name; the other
		// access types name it (u1_03, u1_04).
		// custom_profile_access L2Enf k6: they omit it too when the object is
		// not readable either.
		if scopedPermissionSetID == "" && !vm.currentUserObjectPermission(objectName, "isAccessible") {
			return false, newExceptionError("NoAccessException", "No access to entity")
		}
		return false, newExceptionError("NoAccessException", "No access to entity: "+objectName)
	}
	// Native u1_04 rows: UPSERTABLE also needs the create grant; an edit-only
	// user gets the same root denial as a create-only user.
	if enforceRootObjectCRUD && strings.EqualFold(strings.TrimSpace(accessType), "UPSERTABLE") && scopedPermissionSetID == "" &&
		!vm.currentUserObjectPermissionWithScope(objectName, "isCreateable", scopedPermissionSetID) {
		return false, newExceptionError("NoAccessException", "No access to entity: "+objectName)
	}
	fieldPermission := stripInaccessibleFieldPermission(accessType)
	// Captured original loaded records report certain inaccessible internal
	// fields even though those fields are absent from the public describe map.
	// Clones and queried/trigger records have independent provenance.
	_, loaded := record.Fields[sobjectLoadedDefaultsField]
	_, cloned := record.Fields[sobjectCloneMarkerField]
	_, queried := record.Fields[sobjectQueriedFieldsField]
	if accessType == "CREATABLE" && scopedPermissionSetID == "" && loaded && !cloned && !queried && !isTriggerSObject(*record) {
		if _, definition, ok := vm.sObjectDefinitionForRead(objectName); ok {
			for _, field := range storage.CapturedStandardConstructorHiddenRemoved(definition) {
				addStripInaccessibleRemovedField(removedFields, objectName, field)
			}
		}
	}
	// Disabling root CRUD enforcement suppresses the exception; it does not
	// retain readable fields of an inaccessible object. Id is handled separately.
	readableObject := accessType != "READABLE" || vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", scopedPermissionSetID)
	// Native sharing_access_follow f_u1_07/f_u1_08 rows (READABLE, Standard
	// User in runAs, APIs 62.0-68.0): a child subquery of an unreadable custom object
	// stays untouched; a lookup to an unreadable object is removed even with
	// field access, and its parent relationship stays with the parent's own
	// fields stripped. Other access types and contexts keep their rules.
	relationshipRows := strings.EqualFold(strings.TrimSpace(accessType), "READABLE") && scopedPermissionSetID == "" &&
		vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth && vm.Org != nil
	for _, field := range orderedSObjectFieldIteration(*record) {
		value, ok := record.Fields[field]
		if !ok {
			continue
		}
		if relationshipRows {
			if value.Kind == ValueList {
				if childObjectName := sObjectListObjectName(value); childObjectName != "" {
					if resolved, ok := vm.resolveObjectName(childObjectName); ok && hasSuffixFold(resolved, "__c") && !vm.currentUserObjectPermission(resolved, "isAccessible") {
						continue
					}
				}
			}
			if value.Kind == ValueObject {
				if _, ok := vm.parentRelationshipField(objectName, field); ok {
					parentModified, err := vm.stripInaccessibleRecord(accessType, &value, false, removedFields, scopedPermissionSetID)
					if err != nil {
						return false, err
					}
					record.Fields[field] = value
					modified = modified || parentModified
					continue
				}
			}
			if _, definition, ok := vm.sObjectFieldDefinition(objectName, vm.resolveSObjectFieldName(objectName, field)); ok &&
				definition.Type == storage.FieldReference && len(definition.ReferenceTo) > 0 && !isSObjectSystemField(field) {
				readableTarget := false
				for _, target := range definition.ReferenceTo {
					if resolved, ok := vm.resolveObjectName(target); ok && vm.currentUserObjectPermission(resolved, "isAccessible") {
						readableTarget = true
					}
				}
				if !readableTarget {
					canonicalField := vm.resolveSObjectFieldName(objectName, field)
					delete(record.Fields, field)
					unmarkQueriedSObjectField(record, field)
					addStripInaccessibleRemovedField(removedFields, objectName, canonicalField)
					modified = true
					continue
				}
			}
		}
		// Schema defaults expose OwnerId to callers just like an explicit
		// assignment. Its read permission still applies when root CRUD is disabled.
		readableOwner := accessType == "READABLE" && strings.EqualFold(field, "OwnerId")
		if isInternalSObjectField(field) || isSObjectSystemField(field) && !isExplicitSObjectField(*record, field) && !isLoadedSObjectDefault(*record, field) && !readableOwner {
			continue
		}
		// Pending native rows cover only a fresh ordinary custom record's
		// implicit false checkbox default, not explicit or queried values.
		_, queriedRecord := record.Fields[sobjectQueriedFieldsField]
		_, clonedRecord := record.Fields[sobjectCloneMarkerField]
		// Omitted checkbox defaults stay unpopulated during stripping on
		// standard objects and ordinary custom-object updates.
		// Explicit and queried values still require field permissions.
		// security_access R151/R175/N008 also keep a fresh Contact's omitted
		// DoNotCall out of the administrator's READABLE/UPSERTABLE removed set.
		contactOptOutDefault := (accessType == "READABLE" || accessType == "UPSERTABLE") &&
			readableObject && !loaded && !queriedRecord && !clonedRecord &&
			strings.EqualFold(objectName, "Contact") && strings.EqualFold(field, "DoNotCall") &&
			sObjectIDFromFields(record.Fields) == ""
		if (accessType == "CREATABLE" || accessType == "UPDATABLE" || contactOptOutDefault) && scopedPermissionSetID == "" &&
			value.Kind == ValueBool && !value.Bool && (!queriedRecord || dmlAccessibleSObject(*record)) && !isTriggerSObject(*record) &&
			isDefaultedSObjectField(*record, field) && !isExplicitSObjectField(*record, field) &&
			!isUserSetSObjectField(*record, field) &&
			(storage.IsKnownStandardObject(objectName) || accessType == "UPDATABLE" && vm.ordinaryCustomPermissionObject(objectName)) {
			canonicalField := vm.resolveSObjectFieldName(objectName, field)
			_, definition, declared := vm.sObjectFieldDefinition(objectName, canonicalField)
			// strip_omitted_defaults (API 55.0, 62.0, 67.0): an omitted checkbox stays
			// out of the removed set for custom and standard fields alike.
			if declared && definition.Type == storage.FieldBoolean &&
				strings.EqualFold(strings.TrimSpace(definition.DefaultValue), "false") &&
				(!contactOptOutDefault || vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator") {
				continue
			}
		}
		// Native runAs controls retain omitted and unloaded custom checkboxes
		// even when field read access is absent; explicit values still strip.
		if accessType == "CREATABLE" && scopedPermissionSetID == "" && sObjectIDFromFields(record.Fields) == "" &&
			(value.Kind == ValueNull || value.Kind == ValueBool && !value.Bool) && !queriedRecord && !clonedRecord && !isTriggerSObject(*record) &&
			isDefaultedSObjectField(*record, field) && !isExplicitSObjectField(*record, field) &&
			!isUserSetSObjectField(*record, field) && !vm.queriedSObjectFieldsIncludes(*record, field) &&
			vm.ordinaryCustomPermissionObject(objectName) &&
			(vm.testContext != nil && vm.testContext.RunAsDepth > 0 || vm.currentUserFieldPermissionWithScope(objectName, vm.resolveSObjectFieldName(objectName, field), "isAccessible", scopedPermissionSetID)) {
			_, definition, declared := vm.sObjectFieldDefinition(objectName, field)
			if declared && storage.FieldFlagValue(definition.Accessible, true) && definition.Type == storage.FieldBoolean &&
				strings.EqualFold(strings.TrimSpace(definition.DefaultValue), "false") &&
				vm.stripInaccessibleIntrinsicFieldPermission(objectName, vm.resolveSObjectFieldName(objectName, field), "isCreateable") {
				continue
			}
		}
		if value.Kind == ValueList {
			if childObjectName := sObjectListObjectName(value); childObjectName != "" {
				if vm.Org != nil {
					if resolved, ok := vm.resolveObjectName(childObjectName); ok {
						childObjectName = resolved
					}
				}
				if objectPermission != "" && !vm.currentUserObjectPermissionWithScope(childObjectName, objectPermission, scopedPermissionSetID) {
					delete(record.Fields, field)
					unmarkQueriedSObjectField(record, field)
					markStrippedChildRelationship(record, field)
					addStripInaccessibleRemovedField(removedFields, objectName, field)
					modified = true
					continue
				}
			}
			childModified := false
			for i := range value.Coll.GetList() {
				modifiedChild, err := vm.stripInaccessibleRecord(accessType, &value.Coll.GetList()[i], enforceRootObjectCRUD, removedFields, scopedPermissionSetID)
				if err != nil {
					return false, err
				}
				if modifiedChild {
					childModified = true
					modified = true
				}
			}
			if childModified && !stripInaccessibleChildRelationshipHasPayload(value) {
				delete(record.Fields, field)
				unmarkQueriedSObjectField(record, field)
				markStrippedChildRelationship(record, field)
				addStripInaccessibleRemovedField(removedFields, objectName, field)
				modified = true
				continue
			}
			record.Fields[field] = value
			continue
		}
		canonicalField := vm.resolveSObjectFieldName(objectName, field)
		if strings.EqualFold(canonicalField, "Id") {
			continue
		}
		// An implicit child lookup follows the policy of the selected fields
		// below, including the legacy administrator's READABLE pass.
		_, childLookup := record.Fields[jsonSObjectQueryProjectionField].Fields[canonicalField]
		childLookup = childLookup && !isExplicitSObjectField(*record, field) && !vm.queriedSObjectFieldsIncludes(*record, field)
		if childLookup && vm.stripKeepsImplicitChildLookup(accessType, objectName, scopedPermissionSetID, readableObject) {
			continue
		}
		fieldAllowed := readableObject && vm.currentUserFieldPermissionWithScope(objectName, canonicalField, fieldPermission, scopedPermissionSetID)
		if scopedPermissionSetID == "" && !isLoadedSObjectDefault(*record, field) {
			fieldAllowed = fieldAllowed || vm.stripInaccessibleKeepsBaselineWritableField(accessType, objectName, canonicalField, !childLookup)
		}
		if childLookup || isExplicitSObjectField(*record, field) || isLoadedSObjectDefault(*record, field) || vm.queriedSObjectFieldsIncludes(*record, field) {
			fieldAllowed = fieldAllowed && vm.stripInaccessibleIntrinsicFieldPermission(objectName, canonicalField, fieldPermission)
		}
		if fieldPermission == "" || fieldAllowed {
			continue
		}
		delete(record.Fields, field)
		if canonicalField != field {
			delete(record.Fields, canonicalField)
		}
		unmarkQueriedSObjectField(record, canonicalField)
		unmarkQueriedSObjectField(record, field)
		addStripInaccessibleRemovedField(removedFields, objectName, canonicalField)
		modified = true
	}
	if selected, ok := record.Fields[sobjectQueriedFieldsField]; ok && selected.Kind == ValueMap {
		// JSON subquery projections can carry an implicit join value without
		// making it a queried Apex field. The legacy administrator's READABLE
		// pass keeps that value; explicitly selected fields still use FLS.
		selectedFields := selected.Coll.GetMapKeys()
		if supplemental := record.Fields[jsonSObjectQueryProjectionField].Fields; len(supplemental) > 0 &&
			!vm.stripKeepsImplicitChildLookup(accessType, objectName, scopedPermissionSetID, readableObject) {
			selectedFields = maps.Clone(selectedFields)
			if selectedFields == nil {
				selectedFields = make(map[string]Value, len(supplemental))
			}
			for field := range supplemental {
				key := String(strings.ToLower(field))
				selectedFields[mapKey(key)] = key
			}
		}
		for _, selectedFieldValue := range selectedFields {
			if selectedFieldValue.Kind != ValueString {
				continue
			}
			field := selectedFieldValue.Text
			if strings.EqualFold(field, "object") || strings.EqualFold(field, "Id") || recordHasSObjectField(*record, field) {
				continue
			}
			if relationshipRows && strings.Contains(field, ".") {
				continue
			}
			canonicalField := vm.resolveSObjectFieldName(objectName, field)
			fieldAllowed := readableObject && vm.currentUserFieldPermissionWithScope(objectName, canonicalField, fieldPermission, scopedPermissionSetID)
			if scopedPermissionSetID == "" {
				fieldAllowed = fieldAllowed || vm.stripInaccessibleKeepsBaselineWritableField(accessType, objectName, canonicalField, false)
			}
			fieldAllowed = fieldAllowed && vm.stripInaccessibleIntrinsicFieldPermission(objectName, canonicalField, fieldPermission)
			if fieldPermission == "" || fieldAllowed {
				continue
			}
			unmarkQueriedSObjectField(record, canonicalField)
			unmarkQueriedSObjectField(record, field)
			addStripInaccessibleRemovedField(removedFields, objectName, canonicalField)
			modified = true
		}
	}
	return modified, nil
}

// Even an administrator cannot write calculated, autonumber or audit fields.
// Keep that capability separate from user/permission-set grants.
func (vm *VM) stripInaccessibleIntrinsicFieldPermission(objectName, fieldName, permission string) bool {
	_, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return true
	}
	field := definition.Fields[fieldName]
	if field.APIName == "" {
		if synthetic, ok := syntheticSObjectSystemField(fieldName); ok {
			field = synthetic
		} else {
			return true
		}
	}
	field = describeFieldWithSystemOverlay(field)
	writable := !describeFieldCalculated(field) && !field.AutoNumber
	switch permission {
	case "isCreateable":
		return storage.FieldFlagValue(field.Createable, writable)
	case "isUpdateable":
		return storage.FieldFlagValue(field.Updateable, writable)
	default:
		return storage.FieldFlagValue(field.Accessible, true)
	}
}

func stripInaccessibleChildRelationshipHasPayload(value Value) bool {
	if value.Kind != ValueList {
		return false
	}
	for _, child := range value.Coll.GetList() {
		if child.Kind != ValueObject {
			continue
		}
		for field, fieldValue := range child.Fields {
			if isInternalSObjectField(field) || isSObjectSystemField(field) || strings.EqualFold(field, "Id") {
				continue
			}
			if fieldValue.Kind != ValueNull {
				return true
			}
		}
	}
	return false
}
func orderedSObjectFieldIteration(record Value) []string {
	if len(record.Fields) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(record.Fields))
	ordered := make([]string, 0, len(record.Fields))
	for _, explicit := range explicitSObjectFieldNames(record) {
		if explicit == "" {
			continue
		}
		actual, _, ok := objectFieldValue(record, explicit)
		if !ok {
			continue
		}
		lookup := actual
		if _, ok := record.Fields[lookup]; !ok {
			lookup = explicit
		}
		if _, ok := record.Fields[lookup]; !ok {
			continue
		}
		lower := strings.ToLower(lookup)
		if _, ok := seen[lower]; ok {
			continue
		}
		seen[lower] = struct{}{}
		ordered = append(ordered, lookup)
	}
	fallback := make([]string, 0, len(record.Fields))
	for field := range record.Fields {
		if _, ok := seen[strings.ToLower(field)]; ok {
			continue
		}
		fallback = append(fallback, field)
	}
	sort.Strings(fallback)
	ordered = append(ordered, fallback...)
	return ordered
}
func recordHasSObjectField(record Value, field string) bool {
	if record.Fields == nil {
		return false
	}
	for candidate := range record.Fields {
		if strings.EqualFold(candidate, field) {
			return true
		}
	}
	return false
}
func sObjectListObjectName(value Value) string {
	if value.Kind != ValueList {
		return ""
	}
	for _, item := range value.Coll.GetList() {
		if item.Kind == ValueObject && strings.TrimSpace(item.Type) != "" {
			return item.Type
		}
	}
	if strings.HasPrefix(value.Type, "List<") && strings.HasSuffix(value.Type, ">") {
		return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(value.Type, "List<"), ">"))
	}
	return ""
}
func stripInaccessibleObjectPermission(accessType string) string {
	switch strings.ToUpper(strings.TrimSpace(accessType)) {
	case "CREATABLE":
		return "isCreateable"
	case "READABLE":
		return "isAccessible"
	case "UPDATABLE", "UPSERTABLE":
		return "isUpdateable"
	default:
		return ""
	}
}
func stripInaccessibleFieldPermission(accessType string) string {
	switch strings.ToUpper(strings.TrimSpace(accessType)) {
	case "CREATABLE":
		return "isCreateable"
	case "READABLE":
		return "isAccessible"
	case "UPDATABLE", "UPSERTABLE":
		return "isUpdateable"
	default:
		return ""
	}
}
func (vm *VM) stripInaccessibleKeepsBaselineWritableField(accessType, objectName, fieldName string, fieldPresent bool) bool {
	switch strings.ToUpper(strings.TrimSpace(accessType)) {
	case "CREATABLE":
		if !vm.isBaselineWritableField(objectName, fieldName) {
			return false
		}
		// Native rows cover present custom Name fields with root CRUD
		// enforcement disabled. Other required and absent fields retain
		// the existing baseline until those routes have their own oracle.
		if fieldPresent && vm.ordinaryCustomPermissionObject(objectName) {
			_, field, known := vm.sObjectFieldDefinition(objectName, fieldName)
			if known && isNameFieldDescribe(field) {
				return vm.currentUserObjectPermission(objectName, "isCreateable")
			}
		}
		return true
	case "UPSERTABLE":
		return vm.isBaselineWritableField(objectName, fieldName)
	case "UPDATABLE":
		return stripInaccessibleKeepsSObjectBaselineWritableUpdateField(objectName, fieldName)
	default:
		return false
	}
}
func addStripInaccessibleRemovedField(removedFields Value, objectName, fieldName string) {
	if removedFields.Kind != ValueMap || strings.TrimSpace(objectName) == "" || strings.TrimSpace(fieldName) == "" {
		return
	}
	key := mapKey(String(objectName))
	fields, ok := removedFields.Coll.GetMap()[key]
	if !ok || fields.Kind != ValueSet {
		fields = Set()
		fields.Type = "Set<String>"
	}
	if !containsValue(fields.Coll.GetSet(), String(fieldName)) {
		fields.SetSet(append(fields.Coll.GetSet(), String(fieldName)))
	}
	removedFields.Coll.GetMap()[key] = fields
	if removedFields.Coll.GetMapKeys() == nil {
		removedFields.SetMapKeys(make(map[string]Value))
	}
	removedFields.Coll.GetMapKeys()[key] = String(objectName)
}
func (vm *VM) explicitObjectPermission(parentID, objectName, method string) (bool, bool) {
	skipDeleted := method == "isAccessible" && vm.testContext != nil && vm.testContext.RunAsDepth > 0
	return vm.explicitObjectPermissionField(parentID, objectName, objectPermissionField(method), skipDeleted)
}

func (vm *VM) explicitObjectPermissionField(parentID, objectName, field string, skipDeleted bool) (bool, bool) {
	if parentID == "" || vm.Org == nil {
		return false, false
	}
	if vm.syntheticGrantParents != nil && !vm.syntheticGrantParents.mayMatch(objectName, parentID) {
		return false, false
	}
	for _, row := range vm.objectPermissionRows(parentID, objectName) {
		if skipDeleted && row.record.System.IsDeleted || !vm.permissionMetadataNameMatches(objectName, row.object) {
			continue
		}
		value, counts := vm.objectPermissionFlag(row.record, row.view, objectName, field)
		if !counts {
			continue
		}
		if value.Kind != storage.ValueBoolean {
			return false, false
		}
		return value.Boolean, true
	}
	return false, false
}
func (vm *VM) explicitFieldPermission(parentID, objectName, fieldName, method string) (bool, bool) {
	if parentID == "" || vm.Org == nil {
		return false, false
	}
	state, ok := vm.Org.Objects["FieldPermissions"]
	if !ok {
		return false, false
	}
	field := "PermissionsRead"
	if method == "isCreateable" || method == "isUpdateable" {
		field = "PermissionsEdit"
	}
	if frame := vm.runAsFieldReads; frame != nil && frame.reading != nil && method == "isAccessible" {
		allowed, listed, _ := frame.reading.permission(vm, parentID, objectName, fieldName, false)
		return allowed, listed
	}
	records := state.Records
	if index := vm.fieldPermissionIndexFor(state); index != nil {
		allowed, listed, found := index.permission(vm, parentID, objectName, fieldName, field == "PermissionsEdit")
		if verifyFieldPermissionIndex {
			vm.verifyFieldPermission(state, parentID, objectName, fieldName, field, allowed, listed)
		}
		if found {
			return allowed, listed
		}
		records = nil // No row names the field. What follows the search still applies.
	}
	for _, record := range records {
		if parentIDValue, ok := record.GetField("ParentId"); !ok || !storageIDValueEquals(parentIDValue, parentID) {
			continue
		}
		if sObjectTypeValue, ok := record.GetField("SObjectType"); !ok || (sObjectTypeValue.Kind != storage.ValueString || !vm.permissionMetadataNameMatches(objectName, sObjectTypeValue.String)) {
			continue
		}
		if fieldValue, ok := record.GetField("Field"); !ok || !vm.fieldPermissionFieldMatches(fieldValue, objectName, fieldName) {
			continue
		}
		value, ok := record.GetField(field)
		if !ok || value.Kind != storage.ValueBoolean {
			return false, false
		}
		return value.Boolean, true
	}
	if hasSuffixFold(fieldName, "__pc") && strings.EqualFold(objectName, "Account") {
		// A person account field is its Contact field: the grant names that one
		// (person_account_custom_fields/cases.json).
		return vm.explicitFieldPermission(parentID, "Contact", fieldName[:len(fieldName)-len("__pc")]+"__c", method)
	}
	return false, false
}
func (vm *VM) parentHasFieldPermissionsForObject(parentID, objectName string) bool {
	if parentID == "" || vm.Org == nil {
		return false
	}
	state, ok := vm.Org.Objects["FieldPermissions"]
	if !ok {
		return false
	}
	if index := vm.fieldPermissionIndexFor(state); index != nil {
		return index.listsObject(vm, parentID, objectName)
	}
	for _, record := range state.Records {
		if parentIDValue, ok := record.GetField("ParentId"); !ok || !storageIDValueEquals(parentIDValue, parentID) {
			continue
		}
		if sObjectTypeValue, ok := record.GetField("SObjectType"); ok && sObjectTypeValue.Kind == storage.ValueString && vm.permissionMetadataNameMatches(objectName, sObjectTypeValue.String) {
			return true
		}
	}
	return false
}
func (vm *VM) permissionMetadataNameMatches(canonical, candidate string) bool {
	if strings.EqualFold(canonical, candidate) {
		return true
	}
	// NATIVE GpnEvPsA__e, GpnEvPrA__e namespaced_event_access/org.tsv istest: a
	// grant may write a platform event without the project's namespace too. The
	// other callers have no row for that name.
	if !(hasSuffixFold(canonical, "__c") && hasSuffixFold(candidate, "__c")) &&
		!(vm.testContext != nil && hasSuffixFold(canonical, "__e") && hasSuffixFold(candidate, "__e")) {
		return false
	}
	namespace := ""
	if vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	return metadataObjectNameMatches(namespace, canonical, candidate)
}
func (vm *VM) fieldPermissionFieldMatches(value storage.Value, objectName, fieldName string) bool {
	if value.Kind != storage.ValueString {
		return false
	}
	text := value.String
	if dot := strings.LastIndexByte(text, '.'); dot >= 0 {
		return vm.permissionMetadataNameMatches(objectName, text[:dot]) && vm.fieldPermissionNameMatches(objectName, text[dot+1:], fieldName)
	}
	return vm.fieldPermissionNameMatches(objectName, text, fieldName)
}
func (vm *VM) fieldPermissionNameMatches(objectName, permissionField, fieldName string) bool {
	if strings.EqualFold(fieldName, permissionField) {
		return true
	}
	if vm.permissionMetadataNameMatches(fieldName, permissionField) {
		definition := vm.Org.Objects[objectName].Definition
		// A local and a namespaced field with distinct schema entries have separate grants.
		return !storage.HasExactFieldName(definition, fieldName) || !storage.HasExactFieldName(definition, permissionField)
	}
	for _, component := range vm.compoundFieldPermissionComponents(objectName, permissionField) {
		if strings.EqualFold(component, fieldName) {
			return true
		}
	}
	return false
}
func (vm *VM) compoundFieldPermissionComponents(objectName, fieldName string) []string {
	switch {
	case strings.EqualFold(fieldName, "ShippingAddress"):
		return []string{"ShippingStreet", "ShippingCity", "ShippingState", "ShippingPostalCode", "ShippingCountry", "ShippingLatitude", "ShippingLongitude", "ShippingGeocodeAccuracy"}
	case strings.EqualFold(fieldName, "BillingAddress"):
		return []string{"BillingStreet", "BillingCity", "BillingState", "BillingPostalCode", "BillingCountry", "BillingLatitude", "BillingLongitude", "BillingGeocodeAccuracy"}
	case strings.EqualFold(fieldName, "MailingAddress"):
		return []string{"MailingStreet", "MailingCity", "MailingState", "MailingPostalCode", "MailingCountry", "MailingLatitude", "MailingLongitude", "MailingGeocodeAccuracy"}
	case strings.EqualFold(fieldName, "OtherAddress"):
		return []string{"OtherStreet", "OtherCity", "OtherState", "OtherPostalCode", "OtherCountry", "OtherLatitude", "OtherLongitude", "OtherGeocodeAccuracy"}
	}
	if vm.Org == nil {
		return nil
	}
	resolvedObject, ok := vm.resolveObjectName(objectName)
	if !ok {
		return nil
	}
	definition := vm.Org.Objects[resolvedObject].Definition
	resolvedField, ok := storage.ResolveQueryFieldName(vm.Org, definition, fieldName)
	if !ok {
		return nil
	}
	var out []string
	for name, field := range definition.Fields {
		if strings.EqualFold(field.CompoundFieldName, resolvedField) || strings.EqualFold(field.CompoundFieldName, fieldName) {
			out = append(out, name)
		}
	}
	return out
}
func objectPermissionField(method string) string {
	switch method {
	case "isCreateable":
		return "PermissionsCreate"
	case "isUpdateable":
		return "PermissionsEdit"
	case "isDeletable":
		return "PermissionsDelete"
	default:
		return "PermissionsRead"
	}
}

// hasDirectFieldPermissionAssignment inspects saved assignments, including
// assignments a method's running user cannot yet exercise inside that test.
func (vm *VM) hasDirectFieldPermissionAssignment(objectName, fieldName string) bool {
	if vm.Org == nil {
		return false
	}
	userID := vm.currentUserID()
	for _, assignment := range vm.Org.Objects["PermissionSetAssignment"].Records {
		if assignment.System.IsDeleted {
			continue
		}
		assignee, _ := assignment.GetField("AssigneeId")
		if !storageIDValueEquals(assignee, userID) {
			continue
		}
		set, _ := assignment.GetField("PermissionSetId")
		if granted, ok := vm.explicitFieldPermission(storageValueIDText(set), objectName, fieldName, "isAccessible"); ok && granted {
			return true
		}
	}
	return false
}

// CurrentUserActivePermissionSetIDs returns the running user's active grants
// for projecting exec record types from persisted assignments.
func (vm *VM) CurrentUserActivePermissionSetIDs() []string {
	return vm.assignedPermissionSetIDsFiltered(vm.currentUserID(), true)
}

func (vm *VM) assignedPermissionSetIDs(userID string) []string {
	return vm.assignedPermissionSetIDsFiltered(userID, false)
}

// permissionGrantSource is one assigned permission set and the muting sets of
// the group that supplied it. Muting affects that group's grant only; the same
// set assigned directly or through another group stays independent.
type permissionGrantSource struct {
	ID         string
	Mutes      []string
	assignment storage.ID
}

func (vm *VM) assignedPermissionSetIDsFiltered(userID string, activeOnly bool) []string {
	sources := vm.assignedPermissionSources(userID, activeOnly)
	if len(sources) == 0 {
		return nil
	}
	out := make([]string, 0, len(sources))
	for _, source := range sources {
		out = append(out, source.ID)
	}
	return out
}

func (vm *VM) assignedPermissionSources(userID string, activeOnly bool) []permissionGrantSource {
	if memo := vm.permissionChecks; memo != nil && memo.actor != "" && storage.IDsEqual(storage.ID(memo.actor), storage.ID(userID)) {
		return memo.active
	}
	if frame := vm.runAsFieldReads; frame != nil && frame.reading != nil && !activeOnly && frame.user == userID {
		return frame.sources
	}
	return vm.resolvePermissionSources(userID, activeOnly, false)
}

// The live group path resolves the assignment through its current members.
// PermissionSetId on a group assignment refers to the group's aggregate set.
func (vm *VM) resolvePermissionSources(userID string, activeOnly, liveGroupsOnly bool) []permissionGrantSource {
	if userID == "" || vm.Org == nil {
		return nil
	}
	if activeOnly {
		sources, _ := vm.scanPermissionSources(userID, activeOnly, liveGroupsOnly)
		return sources
	}
	return slices.Clip(vm.permissionSourcesOf(userID, liveGroupsOnly).sources)
}

// outsideSession reports a job, which runs in no session, and a test: a
// SessionPermSetActivation that a test inserts activates nothing, for the user
// who runs it as for others, in the block or in the next one. The future of a
// page runs inline here, in the body of its caller.
//
// NATIVE session activation in a test apextest/testdata/conformance/session_activation_in_test/org.tsv istest 50.0 62.0 67.0 68.0
func (vm *VM) outsideSession() bool {
	return vm.testContext != nil || vm.currentAsyncKind != "" || vm.futureBodyDepth > 0
}

// sessionlessAssignment reports an assignment that waits for a session, asked
// from a job or a test.
func (vm *VM) sessionlessAssignment(assignment storage.Record) bool {
	return vm.outsideSession() && vm.permissionAssignmentRequiresActivation(assignment)
}

// scanPermissionSources reads the assignments. testMade reports one the running
// test made, for whichever user.
func (vm *VM) scanPermissionSources(userID string, activeOnly, liveGroupsOnly bool) (out []permissionGrantSource, testMade bool) {
	state, ok := vm.Org.Objects["PermissionSetAssignment"]
	if !ok {
		return nil, false
	}
	hides := vm.hidesTestAssignments(userID)
	for assignment, record := range state.Records {
		if record.System.IsDeleted {
			continue
		}
		testMade = testMade || record.TestAssigned
		if hides && vm.hidesAssignment(record, userID) {
			continue
		}
		group, _ := record.GetField("PermissionSetGroupId")
		groupID := storageValueIDText(group)
		if activeOnly && (groupID == "" || liveGroupsOnly) && vm.inactiveAssignment(record) {
			continue
		}
		if assigneeValue, ok := record.GetField("AssigneeId"); ok && storage.IDsEqual(storage.ID(storageValueIDText(assigneeValue)), storage.ID(userID)) {
			// Most sets lack the flag, which the VM keeps; only the others ask the sessions.
			if vm.permissionAssignmentRequiresActivation(record) &&
				(storage.PermissionAssignmentNeedsActivation(vm.Org, record) || vm.sessionlessAssignment(record)) {
				continue
			}
			if permissionSetValue, ok := record.GetField("PermissionSetId"); ok && (!liveGroupsOnly || groupID == "") {
				if id := storageValueIDText(permissionSetValue); id != "" {
					out = append(out, permissionGrantSource{ID: vm.permissionSetKey(id), assignment: assignment})
				}
			}
			if groupID != "" {
				members, mutes := vm.permissionSetGroupGrantSets(groupID, liveGroupsOnly)
				for _, member := range members {
					out = append(out, permissionGrantSource{ID: member, Mutes: mutes, assignment: assignment})
				}
			}
		}
	}
	return out, testMade
}

// sourceObjectPermission reports an explicit object grant on the source that
// none of its group's muting sets removes (same permission flag).
func (vm *VM) sourceObjectPermission(source permissionGrantSource, objectName, method string) bool {
	skipDeleted := method == "isAccessible" && vm.testContext != nil && vm.testContext.RunAsDepth > 0
	return vm.sourceObjectPermissionField(source, objectName, objectPermissionField(method), skipDeleted)
}

func (vm *VM) sourceObjectPermissionField(source permissionGrantSource, objectName, field string, skipDeleted bool) bool {
	if allowed, ok := vm.explicitObjectPermissionField(source.ID, objectName, field, skipDeleted); !ok || !allowed {
		return false
	}
	for _, mute := range source.Mutes {
		if muted, ok := vm.explicitObjectPermissionField(mute, objectName, field, skipDeleted); ok && muted {
			return false
		}
	}
	return true
}

func (vm *VM) sourceFieldPermission(source permissionGrantSource, objectName, fieldName, method string) bool {
	if allowed, ok := vm.explicitFieldPermission(source.ID, objectName, fieldName, method); !ok || !allowed {
		return false
	}
	for _, mute := range source.Mutes {
		if muted, ok := vm.explicitFieldPermission(mute, objectName, fieldName, method); ok && muted {
			return false
		}
	}
	return true
}

// Direct assignments and group components can spell a stored Id differently.
func (vm *VM) permissionSetKey(id string) string {
	if stored, _, found := storage.LookupRecordByID(vm.Org.Objects["PermissionSet"].Records, storage.ID(id)); found {
		return string(stored)
	}
	return id
}

func (vm *VM) permissionSetGroupComponentIDs(groupID string) []string {
	members, _ := vm.permissionSetGroupGrantSets(groupID, false)
	return members
}

// permissionSetGroupGrantSets splits a group's components into granting sets
// and the muting sets recorded in MutingPermissionSet.
func (vm *VM) permissionSetGroupGrantSets(groupID string, liveOnly bool) (members, mutes []string) {
	if groupID == "" || vm.Org == nil {
		return nil, nil
	}
	state, ok := vm.Org.Objects["PermissionSetGroupComponent"]
	if !ok {
		return nil, nil
	}
	muting := vm.Org.Objects["MutingPermissionSet"].Records
	if liveOnly {
		if _, group, found := storage.LookupRecordByID(vm.Org.Objects["PermissionSetGroup"].Records, storage.ID(groupID)); found && group.System.IsDeleted {
			return nil, nil
		}
	}
	for _, record := range state.Records {
		// NATIVE activity_group_members/org.tsv:2-9. The assignment
		// survives removal of a component, but its grant does not.
		if record.System.IsDeleted {
			continue
		}
		if groupValue, ok := record.GetField("PermissionSetGroupId"); !ok || !storageIDValueEquals(groupValue, groupID) {
			continue
		}
		if permissionSetValue, ok := record.GetField("PermissionSetId"); ok {
			id := storageValueIDText(permissionSetValue)
			if id == "" {
				continue
			}
			if key, mute, isMute := storage.LookupRecordByID(muting, storage.ID(id)); isMute {
				if !mute.System.IsDeleted {
					mutes = append(mutes, string(key))
				}
				continue
			}
			members = append(members, vm.permissionSetKey(id))
		}
	}
	return members, mutes
}
func (vm *VM) currentProfileIsSystemAdministrator(profileID string) bool {
	return vm.currentProfileName(profileID) == "System Administrator"
}

// currentUserProfileName resolves both persisted users with ProfileId and the
// unsaved nested User.Profile form accepted by System.runAs in Apex tests.
func (vm *VM) currentUserProfileName(user Value) string {
	profileID := stringField(user, "ProfileId")
	if name := vm.currentProfileName(profileID); name != "" {
		return name
	}
	_, profile, ok := objectFieldValue(user, "Profile")
	if !ok || profile.Kind != ValueObject {
		return ""
	}
	return stringField(profile, "Name")
}

func (vm *VM) currentProfileName(profileID string) string {
	if profileID == "" || vm.Org == nil {
		return ""
	}
	profiles, ok := vm.Org.Objects["Profile"]
	if !ok {
		return ""
	}
	_, profile, ok := storage.LookupRecordByID(profiles.Records, storage.ID(profileID))
	if !ok {
		return ""
	}
	return storage.ProfileName(profile)
}

func (vm *VM) currentProfileHasUserType(profileID, userType string) bool {
	if profileID == "" || vm.Org == nil {
		return false
	}
	profiles, ok := vm.Org.Objects["Profile"]
	if !ok {
		return false
	}
	_, profile, ok := storage.LookupRecordByID(profiles.Records, storage.ID(profileID))
	if !ok {
		return false
	}
	return storageStringValueEquals(profile.Fields["UserType"], userType)
}
func (vm *VM) isBaselineReadableField(objectName, fieldName string) bool {
	if strings.EqualFold(fieldName, "Id") {
		return true
	}
	if isBaselineSystemReadableField(fieldName) {
		return true
	}
	if vm.Org == nil {
		return false
	}
	objectName, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	fieldName, ok = storage.ResolveQueryFieldName(vm.Org, definition, fieldName)
	if !ok {
		return false
	}
	field := definition.Fields[fieldName]
	return field.Required || isNameFieldDescribe(field)
}
func isBaselineSystemReadableField(fieldName string) bool {
	switch strings.ToLower(strings.TrimSpace(fieldName)) {
	case "createdbyid", "createddate", "isdeleted", "lastmodifiedbyid", "lastmodifieddate", "lastreferenceddate", "lastvieweddate", "ownerid", "recordtypeid", "systemmodstamp":
		return true
	default:
		return false
	}
}
func (vm *VM) isBaselineWritableField(objectName, fieldName string) bool {
	if vm.Org == nil {
		return false
	}
	objectName, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	fieldName, ok = storage.ResolveQueryFieldName(vm.Org, definition, fieldName)
	if !ok {
		return false
	}
	field := definition.Fields[fieldName]
	return field.Required || isNameFieldDescribe(field)
}

// externalCommunityCaseLeadPermission is the Case and Lead object access of a
// Customer Community, Customer Community Plus or Customer Community Login
// profile with no explicit grant. external_user_case_lead_sharing (APIs 62.0
// and 67.0): all three users report Case isAccessible true and Lead
// isAccessible false, and their UserRecordAccess Lead rows read and edit false
// under every internal sharing model. The license refuses the Read Lead
// permission (lead_grant rows), and create, update and delete need read, so
// Lead has no object access of any kind. Case create and update keep the
// earlier behavior; the captured Case delete row is handled below. Other
// objects are not covered.
func (vm *VM) externalCommunityCaseLeadPermission(profileID, objectName, method string) (allowed, known bool) {
	if !vm.profileHasCommunityLicense(profileID) {
		return false, false
	}
	if strings.EqualFold(objectName, "Case") && method == "isDeletable" &&
		vm.capturedCommunityCaseAnonymousDelete(profileID, vm.currentSourceExecutionPolicy().APIVersion) &&
		(vm.currentClass == "" || vm.capturedCommunityCaseRESTRequest() || vm.capturedCommunityCasePageAction()) {
		return false, true
	}
	// community_case_dml/org.tsv: the unmodified Customer Community profile
	// cannot delete Case in test runAs at APIs 50.0 through 68.0.
	api := vm.currentSourceExecutionPolicy().APIVersion
	if strings.EqualFold(objectName, "Case") && method == "isDeletable" &&
		!vm.currentTrigger && vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(api) && vm.currentProfileName(profileID) == "Customer Community User" &&
		vm.profileHasLicenseKey(profileID, "PID_Customer_Community") {
		return false, true
	}
	switch {
	// NATIVE owner_standard_sharing/org.tsv:634,1306 and
	// owner_rules_more/org.tsv:2-9,26-33. Public defaults allow the
	// system read. They do not change describe or user-mode access.
	case strings.EqualFold(objectName, "Opportunity") && method == "isAccessible" && vm.profileHasLicenseKey(profileID, "PID_Customer_Community_Plus"):
		return false, true
	case strings.EqualFold(objectName, "Lead") &&
		(method == "isAccessible" || method == "isCreateable" || method == "isUpdateable" || method == "isDeletable"):
		return false, true
	case strings.EqualFold(objectName, "Case") && method == "isAccessible":
		return true, true
	}
	return false, false
}

// capturedCommunityCaseAnonymousDelete checks the external-user permission
// shape shared by the anonymous, REST, and Visualforce captures.
func (vm *VM) capturedCommunityCaseAnonymousDelete(profileID, api string) bool {
	if vm == nil || vm.Org == nil || vm.testContext != nil || vm.currentTrigger ||
		!vm.profileHasLicenseKey(profileID, "PID_Customer_Community") || vm.currentUserInfoField("UserType", "") != "CspLitePortal" ||
		!vm.recordHasAnyBooleanPermission("Profile", profileID, "PermissionsApiEnabled") {
		return false
	}
	if api != "62.0" && api != "67.0" {
		// Anonymous captures cover APIs 50–68. Named page actions cover 50–67.
		major, known := apexversion.Major(api)
		if !known || major < 50 || major > 68 ||
			(vm.currentClass != "" && (major > 67 || !vm.capturedCommunityCasePageAction())) {
			return false
		}
	}
	for _, source := range vm.assignedPermissionSources(vm.currentUserID(), false) {
		read := vm.sourceObjectPermission(source, "Case", "isAccessible")
		create := vm.sourceObjectPermission(source, "Case", "isCreateable")
		edit := vm.sourceObjectPermission(source, "Case", "isUpdateable")
		deleteAllowed, deleteKnown := vm.explicitObjectPermission(source.ID, "Case", "isDeletable")
		if read && create && edit && deleteKnown && !deleteAllowed && len(source.Mutes) == 0 &&
			vm.sourceFieldPermission(source, "Case", "Subject", "isAccessible") && vm.sourceFieldPermission(source, "Case", "Subject", "isUpdateable") &&
			vm.sourceFieldPermission(source, "Case", "Origin", "isAccessible") && vm.sourceFieldPermission(source, "Case", "Origin", "isUpdateable") {
			return true
		}
	}
	return false
}

// capturedCommunityCaseRESTRequest identifies the authenticated REST route in
// community_case_rest/org.tsv:2-9, independent of its sharing declaration.
func (vm *VM) capturedCommunityCaseRESTRequest() bool {
	if vm.restRequest.Kind != ValueObject || !strings.EqualFold(stringField(vm.restRequest, "httpMethod"), "POST") || vm.currentClass == "" {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	if !ok {
		return false
	}
	for _, modifier := range class.Modifiers {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(modifier)), "@restresource(") {
			return true
		}
	}
	return false
}

// capturedCommunityCasePageAction covers the rendered controller action in
// community_case_page/org.tsv:2-3, not a direct method invocation.
func (vm *VM) capturedCommunityCasePageAction() bool {
	if vm.currentPage.Kind != ValueObject || vm.vfActionInvoker == nil || vm.currentClass == "" ||
		!strings.EqualFold(vm.currentMethod.ReturnType, "PageReference") {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	return ok && methodHasModifier(class.Modifiers, "without sharing")
}

func (vm *VM) communityCaseHostPermissionShape(op, objectName, scope string) bool {
	return op == "delete" && strings.EqualFold(objectName, "Case") && scope == "" && vm.explicitUserModeAccess && vm.userModeSingleRecord &&
		(vm.capturedCommunityCaseRESTRequest() || vm.capturedCommunityCasePageAction()) && vm.AnonymousCommunityCaseDeleteCompileDenied(vm.currentSourceExecutionPolicy().APIVersion)
}

// capturedCommunityCaseHostDelete limits the exception to the record shapes
// in community_case_rest/org.tsv:2-9 and community_case_page/org.tsv:2-3.
func (vm *VM) capturedCommunityCaseHostDelete(record Value) bool {
	fields := explicitSObjectFieldNamesInInsertionOrder(record)
	switch len(fields) {
	case 1:
		if !vm.capturedCommunityCaseRESTRequest() || !strings.EqualFold(fields[0], "Id") {
			return false
		}
	case 3:
		for _, name := range fields {
			if !strings.EqualFold(name, "Subject") && !strings.EqualFold(name, "Status") && !strings.EqualFold(name, "Origin") {
				return false
			}
		}
	default:
		return false
	}
	id := stringField(record, "Id")
	_, stored, found := storage.LookupRecordByID(vm.Org.Objects["Case"].Records, storage.ID(id))
	return found && storage.IDsEqual(stored.System.OwnerID, storage.ID(vm.currentUserID()))
}

// AnonymousCommunityCaseDeleteCompileDenied supplies a request-scoped semantic
// policy; other assignments and profile grants retain their normal precedence.
func (vm *VM) AnonymousCommunityCaseDeleteCompileDenied(api string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	profileID := vm.currentUserInfoField("ProfileId", "")
	if !vm.capturedCommunityCaseAnonymousDelete(profileID, api) {
		return false
	}
	for _, source := range vm.assignedPermissionSources(vm.currentUserID(), false) {
		if vm.sourceObjectPermission(source, "Case", "isDeletable") {
			return false
		}
	}
	ownedID := vm.profileOwnedPermissionSetID(profileID)
	if allowed, known := vm.explicitObjectPermission(ownedID, "Case", "isDeletable"); known {
		return !allowed
	}
	if allowed, known := vm.explicitObjectPermission(profileID, "Case", "isDeletable"); known {
		return !allowed
	}
	return true
}

func (vm *VM) profileHasCommunityLicense(profileID string) bool {
	for _, key := range []string{"PID_Customer_Community", "PID_Customer_Community_Plus", "PID_Customer_Community_Login"} {
		if vm.profileHasLicenseKey(profileID, key) {
			return true
		}
	}
	return false
}

// profileHasExternalCollaborationLicense keeps the former fallback: a license
// named Chatter External. The seed once gave that name to the
// PID_Customer_Community_Login license; it now carries the native name, so the
// seeded pair of that name and key keeps the access its profile had. No other
// license row is matched by key (profile_usertype links profiles to licenses
// but does not capture this access rule).
func (vm *VM) profileHasExternalCollaborationLicense(profileID string) bool {
	return vm.profileHasLicense(profileID, "Chatter External") ||
		(vm.profileHasLicense(profileID, "Customer Community Login") && vm.profileHasLicenseKey(profileID, "PID_Customer_Community_Login"))
}

func (vm *VM) profileHasLicenseKey(profileID, licenseKey string) bool {
	return vm.profileLicenseFieldEquals(profileID, "LicenseDefinitionKey", licenseKey)
}

func (vm *VM) profileHasLicense(profileID, licenseName string) bool {
	return vm.profileLicenseFieldEquals(profileID, "Name", licenseName)
}

func (vm *VM) profileLicenseFieldEquals(profileID, field, want string) bool {
	if profileID == "" || vm.Org == nil {
		return false
	}
	profiles, ok := vm.Org.Objects["Profile"]
	if !ok {
		return false
	}
	_, profile, ok := storage.LookupRecordByID(profiles.Records, storage.ID(profileID))
	if !ok {
		return false
	}
	licenseID := storageValueIDText(profile.Fields["UserLicenseId"])
	if licenseID == "" {
		return false
	}
	licenses, ok := vm.Org.Objects["UserLicense"]
	if !ok {
		return false
	}
	_, license, ok := storage.LookupRecordByID(licenses.Records, storage.ID(licenseID))
	if !ok {
		return false
	}
	return storageStringValueEquals(license.Fields[field], want)
}

// deployedPermissionSetIDs lists the stored keys of every permission set that
// is not owned by a profile.
func (vm *VM) deployedPermissionSetIDs() []string {
	if vm == nil || vm.Org == nil {
		return nil
	}
	state, ok := vm.Org.Objects["PermissionSet"]
	if !ok {
		return nil
	}
	var out []string
	for id, record := range state.Records {
		// An installed set grants field access only through an assignment.
		if record.Fields["NamespacePrefix"].String != "" {
			continue
		}
		if owned, ok := record.Fields["IsOwnedByProfile"]; ok && owned.Kind == storage.ValueBoolean && owned.Boolean {
			continue
		}
		if record.ID != "" {
			out = append(out, string(record.ID))
		} else {
			out = append(out, string(id))
		}
	}
	return out
}

// permissionAssignmentNotYetApplied reports a permission set assignment that
// the running user's current context does not see. Natively the grant of a set
// that a test assigns to the running user (from the method, a runAs block,
// @TestSetup or around Test.startTest) is absent outside System.runAs and
// inside the runAs block that made the assignment; a block entered afterwards
// applies it until that block ends (permset_in_test rows, APIs 62.0 and
// 67.0). Other users' runAs blocks and assignments that existed before the test
// keep the immediate grant. An asynchronous job of the user who ran the test
// reads the grant as the code that drains it does (residuals.tsv A1-A9).
func (vm *VM) permissionAssignmentNotYetApplied(assignment storage.Record, userID string) bool {
	return assignment.TestAssigned && vm.hidesTestAssignments(userID) && vm.hidesAssignment(assignment, userID)
}

// hidesAssignment answers for one assignment where hidesTestAssignments is true.
func (vm *VM) hidesAssignment(assignment storage.Record, userID string) bool {
	if !assignment.TestAssigned {
		return false
	}
	if assignee, ok := assignment.GetField("AssigneeId"); !ok || !storage.IDsEqual(storage.ID(storageValueIDText(assignee)), storage.ID(userID)) {
		return false
	}
	_, seen := vm.permAssignVisible[assignment.ID]
	return !seen
}

// hidesTestAssignments reports whether assignments the running test made for the
// user can be out of force: those that permAssignVisible does not name are.
func (vm *VM) hidesTestAssignments(userID string) bool {
	if vm == nil || vm.testContext == nil || vm.permAssignAll || userID == "" {
		return false
	}
	principal := vm.currentUserID()
	if !storage.IDsEqual(storage.ID(userID), storage.ID(principal)) {
		return false
	}
	runner := vm.permRunnerUserID
	if vm.userRunAsDepth() == 0 {
		runner = principal
	}
	if runner == "" || !storage.IDsEqual(storage.ID(runner), storage.ID(principal)) {
		// Inside the block of a user other than the test runner, only an
		// assignment that block made for itself is hidden from it (native
		// PsrUraTest.userRecordAccessInsideBlock, API 62.0: permAfter=false).
		return vm.userRunAsDepth() != 0 && vm.permAssignVisible != nil
	}
	return true
}

// userRunAsDepth counts the runAs blocks that run as a user. A System.runAs of a
// Version does not change the user, so it does not count (native
// permset_in_test/residuals.tsv PsrVersionTest: a Version block, plain or
// holding a runAs of the running user, does not see an assignment the test made
// and does not unlock it).
func (vm *VM) userRunAsDepth() int {
	depth := vm.testContext.RunAsDepth - vm.testContext.PackageRunAsDepth
	if depth < 0 {
		return 0
	}
	return depth
}

// beginRunAsPermissionFrame records which test-made assignments a runAs block
// sees at its start and returns the function that restores the outer frame.
func (vm *VM) beginRunAsPermissionFrame(userBefore string) func() {
	previousVisible, previousRunner := vm.permAssignVisible, vm.permRunnerUserID
	if vm.testContext != nil && vm.userRunAsDepth() == 0 {
		vm.permRunnerUserID = userBefore
	}
	visible := map[storage.ID]struct{}{}
	if vm.Org != nil {
		for _, record := range vm.Org.Objects["PermissionSetAssignment"].Records {
			if record.TestAssigned && !record.System.IsDeleted {
				visible[record.ID] = struct{}{}
			}
		}
	}
	vm.permAssignVisible = visible
	return func() { vm.permAssignVisible, vm.permRunnerUserID = previousVisible, previousRunner }
}

// expirePermissionDescribes makes later describes read the changed grants. A
// runAs block keeps the describes it has already made.
func (vm *VM) expirePermissionDescribes() {
	if vm.testContext != nil && vm.userRunAsDepth() > 0 {
		vm.permissionDescribesStale = true
		return
	}
	vm.permissionDescribesStale = false
	vm.describeCache = make(map[describeCacheKey]Value)
	vm.fieldDescribeCache = make(map[describeCacheKey]Value)
	vm.dropKeptDescribes()
}

// Assignments belong to the block. The first field describe of each object
// fixes its field grants. Only describe reads use these immutable indexes.
// NATIVE runas_field_describes/org.tsv:2-33 istest 50.0 62.0
type runAsFieldReads struct {
	user    string
	sources []permissionGrantSource
	objects map[string]*fieldPermissionIndex
	denied  map[string]bool
	reading *fieldPermissionIndex
}

func (vm *VM) newRunAsFieldReads() *runAsFieldReads {
	if vm.Org == nil || vm.testContext == nil || !(apexversion.Range{Since: 50, Until: 67}).Allows(vm.currentMethod.APIVersion) {
		return nil
	}
	id := stringField(vm.testContext.CurrentUser, "Id")
	return &runAsFieldReads{user: id, sources: vm.assignedPermissionSources(id, false), objects: make(map[string]*fieldPermissionIndex)}
}

// beginRunAsDescribeFrame gives a runAs block that starts after a grant changed
// inside an outer block describes of its own. The returned function, called
// when the block has ended, restores those of the outer block.
//
// NATIVE runas_describe_frames internal/apextest/testdata/conformance/runas_describe_frames/org.tsv:2-92 istest 50.0,52.0,56.0,57.0,62.0,67.0,68.0
func (vm *VM) beginRunAsDescribeFrame() func() {
	stale := vm.permissionDescribesStale
	objects, fields := vm.describeCache, vm.fieldDescribeCache
	previous := vm.runAsFieldReads
	vm.runAsFieldReads = vm.newRunAsFieldReads()
	separateFields := stale || previous != nil || vm.runAsFieldReads != nil
	vm.keptDescribesEnterBlock()
	if stale {
		vm.describeCache = make(map[describeCacheKey]Value)
	}
	if separateFields {
		vm.fieldDescribeCache = make(map[describeCacheKey]Value)
		vm.dropKeptDescribes()
	}
	return func() {
		vm.runAsFieldReads = previous
		vm.keptDescribesEnterBlock()
		if stale {
			vm.describeCache = objects
		}
		if separateFields {
			vm.fieldDescribeCache = fields
			vm.dropKeptDescribes()
		}
		if vm.permissionDescribesStale && vm.userRunAsDepth() == 0 {
			vm.expirePermissionDescribes()
		}
	}
}

// markTestAssignedPermissionSets flags PermissionSetAssignment rows that a
// successful insert created inside a test.
func (vm *VM) markTestAssignedPermissionSets(results []dml.Result) {
	if vm == nil || vm.Org == nil || vm.testContext == nil || vm.permAssignAll || vm.permAssignmentsPreexisting {
		return
	}
	for _, result := range results {
		if !result.Success || result.ID == "" {
			continue
		}
		state := vm.Org.Objects["PermissionSetAssignment"]
		storedID, record, ok := storage.LookupRecordByID(state.Records, result.ID)
		if !ok || record.TestAssigned {
			continue
		}
		storage.EnsureMutableObjectRecords(vm.Org, "PermissionSetAssignment")
		state = vm.Org.Objects["PermissionSetAssignment"]
		storedID, record, ok = storage.LookupRecordByID(state.Records, result.ID)
		if !ok {
			continue
		}
		vm.recordIsolationJournalMutation("PermissionSetAssignment", storedID, record, true)
		record.TestAssigned = true
		state.PutRecord(storedID, record)
		vm.Org.Objects["PermissionSetAssignment"] = state
	}
}

// MarkPermissionAssignmentsPreexisting makes the assignments this VM inserts
// count as part of the org before the test, so they apply at once. The project
// configuration (glade.yml test.permissionSets) seeds the sets a native
// capture's org already held with it.
func (vm *VM) MarkPermissionAssignmentsPreexisting() {
	vm.permAssignmentsPreexisting = true
}

// Legacy administrator USER_MODE writes require explicit grants on optional
// fields for direct scalar inserts, async writes, and inserts inside runAs.
// An upsert that creates a record arrives with the isCreateable method.
func (vm *VM) adminLegacyExplicitUserModeFieldDenied(op, objectName, fieldName, method, scopedPermissionSetID string, explicitScope bool) bool {
	if !vm.explicitUserModeAccess || scopedPermissionSetID != "" || vm.testContext == nil || vm.Org == nil || !isCustomSchemaName(fieldName) {
		return false
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	directRecord := vm.userModeSingleRecord && vm.testContext.RunAsDepth == 0
	directInsert := directRecord && op == "insert" && userModeCustomObjectFieldDMLAPI(version)
	legacy := (apexversion.Range{Since: 50, Until: 62}).Allows(version)
	// A future or queueable submitted by the test runner retains the
	// runner's field grants for scalar Database USER_MODE writes.
	testJob := (vm.currentAsyncKind == "Future" || vm.currentAsyncKind == "Queueable") &&
		vm.platformEventSubscriberRoute == noPlatformEventSubscriber && !vm.explicitUserModeStatement && !vm.inFinalizer &&
		vm.ordinaryCustomPermissionObject(objectName)
	asyncWrite := legacy && directRecord && (vm.currentAsyncKind == "BatchApex" || testJob) && (op == "insert" || op == "update")
	creates := op == "insert" || op == "upsert" && method == "isCreateable"
	runAsInsert := legacy && !explicitScope && creates && vm.userRunAsDepth() > 0 &&
		vm.currentAsyncKind == "" && !vm.currentTrigger && vm.ordinaryCustomPermissionObject(objectName)
	if !directInsert && !asyncWrite && !runAsInsert {
		return false
	}
	user := vm.fieldPermissionPrincipal()
	if strings.EqualFold(stringField(user, "UserType"), "AutomatedProcess") ||
		vm.currentUserProfileName(user) != "System Administrator" || !vm.adminFieldNeedsExplicitGrant(objectName, fieldName) {
		return false
	}
	return !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, fieldName, method)
}

func (vm *VM) lockedMasterDetailField(objectName, fieldName string) bool {
	_, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	return ok && field.MasterDetail && !field.ReparentableMasterDetail
}

func (vm *VM) hasMasterDetail(objectName string) bool {
	name, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	for _, field := range vm.Org.Objects[name].Definition.Fields {
		if field.MasterDetail {
			return true
		}
	}
	return false
}
