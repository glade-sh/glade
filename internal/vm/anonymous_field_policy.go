package vm

import (
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Anonymous Apex that runs as the default administrator without a field grant
// cannot see an ordinary custom field the field policy denies: the
// describe field map omits it, SObject.put rejects it as an invalid field, and
// dynamic SOQL reports no such column. Static references to it do
// not compile (sema receives AnonymousPolicyHiddenFields). Native rows:
// admin_optional_field_api_matrix and admin_field_grant_sources anonymous cells.
// At APIs 50–61 the policy covers optional Text fields.
// Named classes, tests and triggers keep the describe-flag behavior.

// anonymousFieldPolicyScope reports an anonymous frame at a policy API whose
// principal is the System Administrator.
func (vm *VM) anonymousFieldPolicyScope() bool {
	if !vm.inTopLevelAnonymousSource() || vm.Org == nil {
		return false
	}
	return (apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) && vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator"
}

// adminFLSStandardFields are the standard fields the default administrator
// needs an explicit field grant for, in every baseline org (native
// case_standard_field_fls rows, API 62.0 and 67.0): anonymous Apex does not see
// them, API 67.0 named queries fail with "No such column", and a permission set
// field grant makes every route see and query them. Keyed by object, lowercase.
var adminFLSStandardFields = map[string]map[string]bool{
	"case": {
		"entitlementid": true, "businesshoursid": true, "milestonestatus": true,
		"slastartdate": true, "slaexitdate": true, "isstopped": true,
		"stopstartdate": true, "isclosedoncreate": true, "productid": true,
		"servicecontractid": true, "assetwarrantyid": true,
	},
}

// adminFLSStandardField reports a standard field that needs an explicit grant.
func adminFLSStandardField(objectName, fieldName string) bool {
	return adminFLSStandardFields[strings.ToLower(strings.TrimSpace(objectName))][strings.ToLower(strings.TrimSpace(fieldName))]
}

// developerContactPreferenceFields are the Contact communication preference
// fields the administrator of a Developer edition org owes to a field grant
// (native contact_preference_fields_ungranted and _granted rows, API 62.0 and
// 67.0; standard_describe_profiles fls-delta of every Developer profile):
// anonymous Apex does not see them and the describe flags of a named test
// report them inaccessible until a permission set grants them. Unlike
// adminFLSStandardFields no row denies them to a named query.
var developerContactPreferenceFields = map[string]bool{"hasoptedoutofemail": true, "donotcall": true}

// developerContactPreferenceField reports one of developerContactPreferenceFields
// in an org whose project declares the Developer edition.
func (vm *VM) developerContactPreferenceField(objectName, fieldName string) bool {
	if vm == nil || vm.Org == nil || !strings.EqualFold(strings.TrimSpace(objectName), "Contact") ||
		!developerContactPreferenceFields[strings.ToLower(strings.TrimSpace(fieldName))] {
		return false
	}
	return slices.Contains(vm.Org.Features, project.StandardFieldEditionDeveloper)
}

// anonymousGrantStandardField reports a standard field anonymous Apex sees
// only through an explicit field grant.
func (vm *VM) anonymousGrantStandardField(objectName, fieldName string) bool {
	return adminFLSStandardField(objectName, fieldName) || vm.developerContactPreferenceField(objectName, fieldName)
}

func (vm *VM) hasAnonymousGrantStandardFields(objectName string) bool {
	return hasAdminFLSStandardFields(objectName) ||
		strings.EqualFold(strings.TrimSpace(objectName), "Contact") && vm.developerContactPreferenceField("Contact", "DoNotCall")
}

func hasAdminFLSStandardFields(objectName string) bool {
	return len(adminFLSStandardFields[strings.ToLower(strings.TrimSpace(objectName))]) > 0
}

// adminFieldNeedsExplicitGrant reports a field whose access the default
// administrator owes to a profile or permission set grant: an optional custom
// field on an ordinary custom object, or one of adminFLSStandardFields.
// The managed_set_options test rows at 67.0/68.0 exempt the packaged
// field, not subscriber-created fields on that object.
func (vm *VM) adminFieldNeedsExplicitGrant(objectName, fieldName string) bool {
	// Saved inline test queries reached LastTransferDate in system mode
	// through API 66. Secure defaults enforce its field grant at API 67.
	if strings.EqualFold(objectName, "Lead") && strings.EqualFold(fieldName, "LastTransferDate") {
		return vm.testContext != nil && vm.staticSOQLQuery && vm.adminStandardFLSRoute
	}
	if adminFLSStandardField(objectName, fieldName) {
		// Only the routes the native rows prove apply the standard field rule:
		// anonymous visibility and default-mode queries (adminStandardFLSRoute).
		// Describe flags, stripInaccessible, explicit USER_MODE and user-mode DML
		// keep their earlier behavior (no rows; parked).
		return vm.adminStandardFLSRoute
	}
	if (vm.currentMethod.APIVersion == "67.0" || vm.currentMethod.APIVersion == "68.0") && vm.testContext != nil && vm.installedManagedPackageObject(objectName) {
		object, _, objectOK := vm.describeObjectDefinition(objectName)
		_, field, fieldOK := vm.sObjectFieldDefinition(objectName, fieldName)
		objectNS, objectQualified := namespaceTokenPrefix(object)
		fieldNS, fieldQualified := namespaceTokenPrefix(field.APIName)
		if objectOK && fieldOK && objectQualified && fieldQualified && strings.EqualFold(objectNS, fieldNS) {
			return false
		}
	}
	return vm.ordinaryCustomPermissionObject(objectName) && isCustomSchemaName(fieldName) && !vm.customFieldHasIntrinsicAccess(objectName, fieldName)
}

// Secure-default insert statements check the administrator's effective grants.
// A deployed but unassigned permission set does not grant an optional field.
func (vm *VM) defaultInsertFieldError(value Value) error {
	for index, record := range dmlAccessRecords(value) {
		if record.Kind != ValueObject {
			continue
		}
		object := vm.canonicalSObjectValueType(record)
		switch object {
		case "Case":
			if value.Kind != ValueObject {
				continue
			}
		case "Task", "Product2", "Contact", "Account":
		default:
			continue
		}
		denied := vm.defaultInsertDeniedFields(record, object)
		if len(denied) != 0 {
			return userModeFieldDMLException("insert", object, record, denied, index)
		}
	}
	return nil
}

// Partial-result inserts use this check only for a single Case.
func (vm *VM) defaultCaseInsertDeniedFields(record Value) []string {
	if record.Kind != ValueObject || !strings.EqualFold(vm.canonicalSObjectValueType(record), "Case") {
		return nil
	}
	return vm.defaultInsertDeniedFields(record, "Case")
}

func (vm *VM) defaultInsertDeniedFields(record Value, object string) []string {
	if vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth != 0 ||
		vm.currentMethod.ClassName == "" || vm.currentTrigger || vm.currentAsyncKind != "" {
		return nil
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if api != "67.0" && api != "68.0" {
		return nil
	}
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) != "System Administrator" {
		return nil
	}
	var denied []string
	for _, name := range explicitSObjectFieldNamesInInsertionOrder(record) {
		if !isCustomSchemaName(name) {
			continue
		}
		fieldName := vm.resolveSObjectFieldName(object, name)
		_, field, _ := vm.sObjectFieldDefinition(object, fieldName)
		if vm.customFieldHasIntrinsicAccess(object, fieldName) {
			continue
		}
		// The Contact list capture writes a DateTime. The Account
		// captures write a multipicklist or projected Person Account fields.
		if object == "Contact" && field.Type != storage.FieldDateTime ||
			object == "Account" && field.Type != storage.FieldMultiPicklist && !hasSuffixFold(fieldName, "__pc") {
			continue
		}
		if !vm.anyFieldPermissionGrant(object, fieldName) && !(object == "Case" && vm.assignedCaseFieldGrants(user)) {
			continue
		}
		if !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), object, fieldName, "isCreateable") {
			denied = append(denied, fieldName)
		}
	}
	return denied
}

// assignedCaseFieldGrants reports an assigned permission set, or a member of an
// assigned group, that lists Case field permissions. Every g2p_case_grants row
// has one; an org without any keeps its earlier behavior.
func (vm *VM) assignedCaseFieldGrants(user Value) bool {
	profileSet := vm.profileOwnedPermissionSetID(stringField(user, "ProfileId"))
	for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), false) {
		if !storage.IDsEqual(storage.ID(source.ID), storage.ID(profileSet)) &&
			vm.parentHasFieldPermissionsForObject(source.ID, "Case") {
			return true
		}
	}
	return false
}

// testCaseTextDescribeNeedsGrant applies the g2p_case_grants describe rows at
// APIs 50.0 through 68.0. All three flags of an optional custom Text field
// follow read access, so a read-only grant is enough.
func (vm *VM) testCaseTextDescribeNeedsGrant(objectName, fieldName string) bool {
	if vm.testContext == nil || vm.testContext.RunAsDepth != 0 || vm.Org == nil ||
		!strings.EqualFold(objectName, "Case") || !isCustomSchemaName(fieldName) {
		return false
	}
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return false
	}
	_, field, ok := vm.sObjectFieldDefinition("Case", fieldName)
	if !ok || field.Type != storage.FieldString || field.Formula != "" || vm.customFieldHasIntrinsicAccess("Case", fieldName) {
		return false
	}
	user := vm.fieldPermissionPrincipal()
	return vm.currentUserProfileName(user) == "System Administrator" && vm.assignedCaseFieldGrants(user)
}

// installedManagedPackageObject reports whether objectName's canonical name
// carries a namespace token other than the org's own: the shape of an object
// an installed managed package provides in a subscriber org. The packaged
// fields of such an object keep the administrator's unrestricted access
// (managed_set_options native rows: the packaged field inserts in a fresh
// subscriber org with no explicit grant).
func (vm *VM) installedManagedPackageObject(objectName string) bool {
	name, _, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return false
	}
	namespace, qualified := namespaceTokenPrefix(name)
	if !qualified {

		return false
	}
	return vm.Org == nil || !strings.EqualFold(namespace, vm.Org.Namespace)
}

// policyHiddenField reports a field the principal cannot read under the field
// policy: an existing optional custom field of an ordinary custom object or a
// standard field in adminFLSStandardFields.
func (vm *VM) policyHiddenField(objectName, fieldName string) bool {
	legacy := apexversion.Before(vm.currentMethod.APIVersion, 62)
	if !legacy && vm.anonymousGrantStandardField(objectName, fieldName) {
		saved := vm.adminStandardFLSRoute
		vm.adminStandardFLSRoute = true
		defer func() { vm.adminStandardFLSRoute = saved }()
		return !vm.currentUserFieldPermission(objectName, fieldName, "isAccessible")
	}
	if !vm.ordinaryCustomPermissionObject(objectName) {
		return false
	}
	definition, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	if !ok || !isCustomSchemaName(field.APIName) || vm.customFieldHasIntrinsicAccess(objectName, field.APIName) {
		return false
	}
	// Grants name the resolved table even when the query used a short name.
	// Under a prefix declared nowhere they give no access, as in v0.5.4.
	if _, undeclared := vm.Org.UndeclaredLocalName(objectName); definition.APIName != "" && !undeclared {
		objectName = definition.APIName
	}
	if legacy {
		if !isLegacyOptionalTextField(field) {
			return false
		}
		user := vm.fieldPermissionPrincipal()
		return !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, field.APIName, "isAccessible")
	}
	return !vm.currentUserFieldPermission(objectName, field.APIName, "isAccessible")
}

// Anonymous string access needs a grant for optional custom Text fields. Of
// the standard objects only those with object permissions have rows: a
// project's field on any other, an industry object among them, stays visible.
// NATIVE parent_key_more/org.tsv:178-193 anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) anonymousTextHidden(object, name string) bool {
	if !isCustomSchemaName(name) || !vm.anonymousFieldPolicyScope() {
		return false
	}
	_, field, ok := vm.sObjectFieldDefinition(object, name)
	if !ok || !isLegacyOptionalTextField(field) {
		return false
	}
	if vm.ordinaryCustomPermissionObject(object) {
		return vm.policyHiddenField(object, name)
	}
	return storage.PermissionableStandardObject(object) && vm.adminFieldLacksEffectiveGrant(object, name, "isAccessible", "", false)
}

func (vm *VM) anonymousPolicyHiddenField(objectName, fieldName string) bool {
	return vm.anonymousFieldPolicyScope() && vm.policyHiddenField(objectName, fieldName)
}

// anonymousPolicyHiddenQueryField returns the first direct field of query
// that anonymous Apex cannot see.
func (vm *VM) anonymousPolicyHiddenQueryField(query soql.Query) (string, bool) {
	if !vm.anonymousFieldPolicyScope() || !(vm.ordinaryCustomPermissionObject(query.Object) || vm.hasAnonymousGrantStandardFields(query.Object)) {
		return "", false
	}
	fields := append([]string(nil), query.Fields...)
	fields = append(fields, soqlConditionFields(query.Where)...)
	for _, order := range query.Order {
		fields = append(fields, order.Field)
	}
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" || strings.ContainsAny(field, ". ()\t\r\n") {
			continue
		}
		if vm.policyHiddenField(query.Object, field) {
			return field, true
		}
	}
	return "", false
}

// AnonymousPolicyHiddenFields lists, per object, the custom fields named in
// source that anonymous Apex at apiVersion cannot see when it runs as the
// default administrator without a field grant. Names are local to the org
// namespace. A field whose name does not occur in source cannot be referenced
// statically, so it is not checked.
func (vm *VM) AnonymousPolicyHiddenFields(apiVersion, source string) map[string][]string {
	if vm == nil || vm.Org == nil || vm.testContext != nil {
		return nil
	}
	saved := vm.currentMethod.APIVersion
	vm.currentMethod.APIVersion, vm.typeContextNow = apiVersion, nil
	defer func() { vm.currentMethod.APIVersion, vm.typeContextNow = saved, nil }()
	if !vm.anonymousFieldPolicyScope() {
		return nil
	}
	legacyRecordTypes := (apexversion.Range{Since: 50, Until: 62}).Allows(apiVersion) && len(vm.deployedFieldGrantExclusions) != 0
	defer vm.beginPermissionCheckMemo()()
	lower := strings.ToLower(source)
	prefix := ""
	if vm.Org.Namespace != "" {
		prefix = strings.ToLower(vm.Org.Namespace) + "__"
	}
	local := func(name string) string {
		if prefix != "" && strings.HasPrefix(strings.ToLower(name), prefix) {
			return name[len(prefix):]
		}
		return name
	}
	var hidden map[string][]string
	for objectName, state := range vm.Org.Objects {
		standard := storage.IsKnownStandardObject(objectName)
		if !standard && (!isCustomSchemaName(objectName) || !vm.ordinaryCustomPermissionObject(objectName)) {
			continue
		}
		pairedSets := vm.deployedFieldGrantExclusions[objectName]
		for fieldName, field := range state.Definition.Fields {
			name := field.APIName
			if name == "" {
				name = fieldName
			}
			if !isCustomSchemaName(name) || !strings.Contains(lower, strings.ToLower(local(name))) {
				continue
			}
			// NATIVE parent_key_more/org.tsv:110-141,146-177
			denied := false
			if standard {
				denied = vm.anonymousTextHidden(objectName, name)
			} else {
				denied = vm.policyHiddenField(objectName, name)
			}
			if !standard && !denied && legacyRecordTypes && len(pairedSets) != 0 && !vm.customFieldHasIntrinsicAccess(objectName, name) {
				// The deployed field and record-type grant used the same
				// assignment in developer_saved_query at APIs 50–61.
				for id := range pairedSets {
					if allowed, _ := vm.explicitFieldPermission(id, objectName, name, "isAccessible"); allowed {
						user := vm.fieldPermissionPrincipal()
						denied = !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, name, "isAccessible")
						break
					}
				}
			}
			if denied {
				if hidden == nil {
					hidden = make(map[string][]string)
				}
				hidden[local(objectName)] = append(hidden[local(objectName)], local(name))
			}
		}
	}
	standardFields := adminFLSStandardFields
	if vm.developerContactPreferenceField("Contact", "DoNotCall") {
		standardFields = maps.Clone(adminFLSStandardFields)
		standardFields["contact"] = developerContactPreferenceFields
	}
	for objectName, fieldNames := range standardFields {
		for fieldName := range fieldNames {
			if !strings.Contains(lower, fieldName) {
				continue
			}
			canonical, ok := vm.standardPolicyFieldName(objectName, fieldName)
			if !ok || !vm.policyHiddenField(objectName, canonical) {
				continue
			}
			if hidden == nil {
				hidden = make(map[string][]string)
			}
			object, _ := vm.resolveObjectName(objectName)
			hidden[object] = append(hidden[object], canonical)
		}
	}
	for _, fields := range hidden {
		sort.Strings(fields)
	}
	return hidden
}

// standardPolicyFieldName returns the catalog spelling of a standard field that
// the org defines.
func (vm *VM) standardPolicyFieldName(objectName, fieldName string) (string, bool) {
	_, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	if !ok {
		return "", false
	}
	return field.APIName, true
}
