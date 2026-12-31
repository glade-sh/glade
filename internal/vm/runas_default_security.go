package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) runAsSecureDefaults() bool {
	return !vm.currentTrigger && vm.runAsSecureDefaultsAnyContext()
}

// runAsSecureDefaultsAnyContext is runAsSecureDefaults without the trigger
// exclusion. Native api67leads rows run the same unqualified statements inside
// a trigger body under runAs at API 67 and 68 and report the class-route
// outcomes for a non-owner text update and for a delete without the grant.
func (vm *VM) runAsSecureDefaultsAnyContext() bool {
	return vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth &&
		apexversion.AtLeast(vm.currentMethod.APIVersion, 67)
}

// Owned sharing_update_observations rows report DmlException, rather than the
// explicit USER_MODE preflight exception, for a non-owner scalar text update
// on a Private custom object from source API 67. CRUD/FLS checks precede this
// route choice. Other payloads and access modes retain their existing paths.
func (vm *VM) defaultRunAsPrivateTextUpdate(op string, value Value) bool {
	if op != "update" || value.Kind != ValueObject || !vm.runAsSecureDefaultsAnyContext() || vm.Org == nil {
		return false
	}
	objectName, ok := vm.resolveObjectName(value.Type)
	if !ok || !hasSuffixFold(objectName, "__c") {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	if !strings.EqualFold(strings.TrimSpace(definition.SharingModel), "Private") {
		return false
	}
	_, id, present := objectFieldValue(value, "Id")
	text, valid := idValueText(id)
	if !present || !valid {
		return false
	}
	stored, found := vm.findOrgRecord(objectName, storage.ID(text))
	if !found || stored.System.OwnerID == "" || vm.currentUserCanWriteRecord(objectName, stored, vm.currentUserID(), op) {
		return false
	}
	// Custom OwnerId metadata can also name Group, but these observations
	// retain a User owner. Do not extend the exception rule to queue owners.
	ownerType, found := vm.sObjectNameForID(string(stored.System.OwnerID))
	if !found || !strings.EqualFold(ownerType, "User") {
		return false
	}
	hasText := false
	for name, fieldValue := range value.Fields {
		if isInternalSObjectField(name) || strings.EqualFold(name, "Id") {
			continue
		}
		// Insert callers carry local bookkeeping system fields that are not
		// user writes. Keep explicit system-field and queried payloads out.
		if dmlAccessibleSObject(value) && isSObjectSystemField(name) && !strings.EqualFold(name, "OwnerId") && !isExplicitSObjectField(value, name) && !isUserSetSObjectField(value, name) {
			continue
		}
		field, exists := definition.Fields[vm.resolveSObjectFieldName(objectName, name)]
		if !exists {
			return false
		}
		if strings.EqualFold(field.APIName, "OwnerId") && field.Type == storage.FieldReference && strings.EqualFold(field.RelationshipName, "Owner") {
			ownerText, ownerValid := idValueText(fieldValue)
			if !ownerValid || !storage.IDsEqual(storage.ID(ownerText), stored.System.OwnerID) {
				return false
			}
			userTarget := false
			for _, target := range field.ReferenceTo {
				userTarget = userTarget || strings.EqualFold(target, "User")
			}
			if userTarget {
				continue
			}
		}
		if field.Type != storage.FieldString || fieldValue.Kind != ValueString {
			return false
		}
		hasText = true
	}
	if !hasText {
		return false
	}
	return true
}

// C137 DEFAULT denials distinguish unreadable objects from readable objects
// without write permission. Explicit modes keep their own enforcement path.
func (vm *VM) defaultRunAsDMLDenial(op string, value Value) error {
	err := vm.defaultRunAsDMLDenialUnnoted(op, value)
	if err != nil {
		vm.noteDefaultRunAsDML(op, value, err)
	}
	return err
}

func (vm *VM) defaultRunAsDMLDenialUnnoted(op string, value Value) error {
	if !vm.runAsSecureDefaults() && !(op == "delete" && vm.runAsSecureDefaultsAnyContext()) {
		return nil
	}
	switch op {
	case "insert", "update", "delete", "upsert":
	default:
		return nil
	}
	permission, _ := userModeDMLPermissions(op)
	for _, record := range dmlAccessRecords(value) {
		if record.Kind != ValueObject {
			continue
		}
		objectName := record.Type
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			objectName = canonical
		}
		if !vm.currentUserObjectPermission(objectName, "isAccessible") {
			return newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName))
		}
		if vm.currentUserObjectPermission(objectName, permission) {
			continue
		}
		// Native api67leads rows: a readable object that lacks only the delete
		// grant reports the same TypeException as the no-grant capture.
		// The g2p_undelete setup also captures a Case insert with Delete
		// granted and Create denied. That insert raises the same TypeException.
		if op != "delete" && !(op == "insert" && objectName == "Case") &&
			(vm.currentUserObjectPermission(objectName, "isCreateable") ||
				vm.currentUserObjectPermission(objectName, "isUpdateable") ||
				vm.currentUserObjectPermission(objectName, "isDeletable")) {
			continue // The readable denial capture has no create/edit/delete grants.
		}
		return readonlyObjectDMLException(op, objectName, vm.currentSourceExecutionPolicy().APIVersion)
	}
	return nil
}

// readonlyObjectDMLException is the statement failure for a readable object
// without the operation's grant: upsert reports the field-access DmlException,
// insert, update and delete report SecurityException through API 57 and
// TypeException from API 58.
func readonlyObjectDMLException(op, objectName, version string) error {
	if op == "upsert" {
		message := fmt.Sprintf("Operation failed due to fields being inaccessible on Sobject %s, check errors on Exception or Result! ", objectName)
		exception := Object("DmlException")
		exception.Fields["message"] = String(message)
		exception.Fields["__dmlErrors"] = dmlExceptionErrorDetails([]dml.Result{{Error: message, StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"}}, []string{objectName})
		return &apexThrowError{value: exception}
	}
	kind := "TypeException"
	if apexversion.Before(version, 58) {
		kind = "SecurityException"
	}
	return newExceptionError(kind, fmt.Sprintf("DML operation %s not allowed on %s", strings.ToUpper(op), objectName))
}

func (vm *VM) explicitRunAsDMLContext() bool {
	return vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth && vm.Org != nil
}

// sharing_access_modes covers ordinary custom-object denials back to API 50.
// The standard-object DML and sharing captures start at 59.
func (vm *VM) runAsObjectDenialAtVersion(version, objectName string) bool {
	return apexversion.AtLeast(version, 59) ||
		apexversion.AtLeast(version, apexversion.MinSourceMajor) && vm.ordinaryCustomPermissionObject(objectName)
}

// explicitRunAsMissingGrant resolves a record's object when the running user
// can read it but lacks the grant the operation needs: create for insert, edit
// for update, delete for delete, and both create and edit for upsert.
func (vm *VM) explicitRunAsMissingGrant(op string, record Value) (string, bool) {
	if record.Kind != ValueObject {
		return "", false
	}
	objectName, ok := vm.resolveObjectName(record.Type)
	if !ok || !vm.currentUserObjectPermission(objectName, "isAccessible") || vm.portalUpdateDeniedBySharing(op, objectName, record) {
		return "", false
	}
	switch op {
	case "insert":
		return objectName, !vm.currentUserObjectPermission(objectName, "isCreateable")
	case "update":
		return objectName, !vm.currentUserObjectPermission(objectName, "isUpdateable")
	case "delete":
		return objectName, !vm.currentUserObjectPermission(objectName, "isDeletable")
	case "upsert":
		return objectName, !vm.currentUserObjectPermission(objectName, "isCreateable") && !vm.currentUserObjectPermission(objectName, "isUpdateable")
	case "undelete":
		if vm.caseUndeleteTargetUsesRowAccess(record) {
			return "", false
		}
		return objectName, !vm.currentUserObjectPermission(objectName, "isDeletable")
	}
	return "", false
}

// undeleteGrantFailure is the row failure for an undelete without the delete
// grant (native sharing_access_follow f_undelete_obj rows, APIs 62.0-68.0).
func undeleteGrantFailure(id storage.ID) dml.Result {
	return dml.Result{ID: id, Error: undeleteGrantDenial, StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"}
}

const undeleteGrantDenial = "Entity type is not undeletable"

// Denied USER_MODE undelete throws SecurityException through API 57 and
// DmlException with row details from API 58, for both permission and sharing denials.
func (vm *VM) runAsUndeleteException(results []dml.Result, objectName string) error {
	err := statementDMLException("undelete", results, []string{objectName})
	if apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 58) {
		return legacyUserModeSecurityException(err, "SecurityException")
	}
	return err
}

// In runAs, explicit USER_MODE operations on a readable custom object without
// the required grant raise SecurityException through API 57 and TypeException
// from 58. Upsert reports the inaccessible fields in a DmlException. See the
// sharing_access_modes d1 rows and C137_353-359/374-380 for read-only grants.
func (vm *VM) explicitRunAsObjectDMLDenial(op string, value Value, legacyUndeleteInput bool) error {
	err := vm.explicitRunAsObjectDMLDenialUnnoted(op, value, legacyUndeleteInput)
	if err != nil {
		vm.noteExplicitRunAsDML(op, value, legacyUndeleteInput, err)
	}
	return err
}

func (vm *VM) explicitRunAsObjectDMLDenialUnnoted(op string, value Value, legacyUndeleteInput bool) error {
	switch op {
	case "insert", "update", "delete", "upsert", "undelete":
	default:
		return nil
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	minVersion := apexversion.MinSourceMajor
	if op == "undelete" && !legacyUndeleteInput {
		minVersion = 62
	}
	// NATIVE shipped_profile_access PfDml and custom_setting_access SeHier.
	// A readable object reports the missing operation even before API 59.
	projectWrite := (op == "insert" || op == "delete") && vm.projectPermissionsApply()
	if (!projectWrite && !vm.explicitRunAsDMLContext()) || !apexversion.AtLeast(version, minVersion) {
		return nil
	}
	// Legacy captures cover a scalar statement and a singleton ID list
	// passed to Database.undelete with an explicit allOrNone argument on an ordinary custom object.
	legacyUndelete := op == "undelete" && apexversion.Before(version, 62)
	records := dmlAccessRecords(value)
	if len(records) == 0 || legacyUndelete && len(records) != 1 {
		return nil
	}
	defer vm.beginCaseShareLookup()()
	defer vm.beginRecordAccessPass()()
	objectName := ""
	for _, record := range records {
		name, denied := vm.explicitRunAsMissingGrant(op, record)
		if !denied || objectName != "" && name != objectName {
			return nil
		}
		objectName = name
	}
	// The childsubq_nonadmin captures also cover standard-object updates from API 50.
	if !projectWrite && op != "update" && op != "undelete" && !vm.runAsObjectDenialAtVersion(version, objectName) {
		// The Customer Community Case probe reports the readable-object
		// delete denial as a TypeException starting at API 58.0.
		if version != "58.0" || op != "delete" || objectName != "Case" {
			return nil
		}
		profile := vm.currentUserInfoField("ProfileId", "")
		if allowed, known := vm.externalCommunityCaseLeadPermission(profile, objectName, "isDeletable"); allowed || !known {
			return nil
		}
	}
	if op == "undelete" {
		if legacyUndelete && !vm.ordinaryCustomPermissionObject(objectName) {
			return nil
		}
		results := make([]dml.Result, len(records))
		for i, record := range records {
			results[i] = undeleteGrantFailure(sObjectIDFromFields(record.Fields))
		}
		return vm.runAsUndeleteException(results, objectName)
	}
	if op == "upsert" {
		var fields []string
		for _, field := range explicitSObjectFieldNamesInInsertionOrder(records[0]) {
			if !strings.EqualFold(field, "Id") {
				fields = append(fields, vm.resolveSObjectFieldName(objectName, field))
			}
		}
		return userModeFieldDMLException(op, objectName, records[0], fields, 0)
	}
	return readonlyObjectDMLException(op, objectName, version)
}

// explicitRunAsPartialFailures is the allOrNone=false counterpart in runAs. It
// fails each row of an object without the needed grant, and only that row: the
// others, also of the same list, go on to the save. denied counts the failed rows.
// Insert and update rows carry CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, delete rows
// DELETE_FAILED, with the text of the exception that a call with allOrNone throws.
//
// NATIVE partial_user_mode/org.tsv istest 50.0, 62.0, 67.0; sharing_access_modes d1.
func (vm *VM) explicitRunAsPartialFailures(op string, value Value, explicitAllOrNoneIDList bool) (failures []dml.Result, denied int) {
	failures, denied = vm.explicitRunAsPartialFailuresUnnoted(op, value, explicitAllOrNoneIDList)
	if denied > 0 {
		vm.noteExplicitRunAsRows(op, value, explicitAllOrNoneIDList, failures)
	}
	return failures, denied
}

func (vm *VM) explicitRunAsPartialFailuresUnnoted(op string, value Value, explicitAllOrNoneIDList bool) (failures []dml.Result, denied int) {
	// NATIVE limited_profile_baseline_access. A partial USER_MODE insert
	// returns an object denial in each SaveResult, including on older APIs.
	projectInsert := op == "insert" && vm.projectPermissionsApply()
	if !projectInsert && !vm.explicitRunAsDMLContext() {
		return nil, 0
	}
	records := dmlAccessRecords(value)
	defer vm.beginCaseShareLookup()()
	defer vm.beginRecordAccessPass()()
	for i, record := range records {
		failure, refused := vm.explicitRunAsRowDenial(op, record, explicitAllOrNoneIDList && len(records) == 1)
		if !refused {
			continue
		}
		if failures == nil {
			failures = make([]dml.Result, len(records))
		}
		failures[i] = failure
		denied++
	}
	// No row has code below API 50. It keeps the answer of 0.5.4: such a call throws,
	// except an insert of which every record is refused.
	if !vm.newRefusals() && !(projectInsert && denied == len(records)) {
		return nil, 0
	}
	return failures, denied
}

func (vm *VM) explicitRunAsRowDenial(op string, record Value, explicitAllOrNoneID bool) (dml.Result, bool) {
	if record.Kind != ValueObject {
		return dml.Result{}, false
	}
	object, ok := vm.resolveObjectName(record.Type)
	if !ok {
		return dml.Result{}, false
	}
	id := sObjectIDFromFields(record.Fields)
	accessible := vm.currentUserObjectPermission(object, "isAccessible")
	failure := dml.Result{ID: id, StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"}
	if op == "delete" {
		failure.StatusCode = "DELETE_FAILED"
	}
	if op == "insert" {
		failure.ID = ""
	}
	if !accessible {
		if op == "undelete" || vm.portalUpdateDeniedBySharing(op, object, record) {
			return dml.Result{}, false
		}
		failure.Error = fmt.Sprintf("Access to entity '%s' denied", object)
		return failure, true
	}
	if _, denied := vm.explicitRunAsMissingGrant(op, record); !denied || op == "upsert" && id != "" {
		return dml.Result{}, false
	}
	action := op
	switch op {
	case "insert", "update", "delete":
	case "upsert":
		action = "insert"
	case "undelete":
		// Before API 62 the saved partial undelete probe supplies a single
		// custom-object ID and an explicit allOrNone argument.
		if version := vm.currentSourceExecutionPolicy().APIVersion; !vm.runAsObjectDenialAtVersion(version, object) ||
			apexversion.Before(version, 62) && !(explicitAllOrNoneID && vm.ordinaryCustomPermissionObject(object)) {
			return dml.Result{}, false
		}
		return undeleteGrantFailure(id), true
	default:
		return dml.Result{}, false
	}
	failure.Error = fmt.Sprintf("DML operation %s not allowed on %s", strings.ToUpper(action), object)
	return failure, true
}

// C137_184/226 and C137_352/373 capture allOrNone=false insert on homogeneous
// unreadable or readonly lists: each row is a failed SaveResult without writes.
// Mixed permission lists and partially writable objects retain their old path.
func (vm *VM) defaultRunAsInsertFailures(value Value) ([]dml.Result, bool) {
	results, handled := vm.defaultRunAsInsertFailuresUnnoted(value)
	if handled && hasDMLFailures(results) {
		vm.noteDefaultInsertRows(value, results)
	}
	return results, handled
}

func (vm *VM) defaultRunAsInsertFailuresUnnoted(value Value) ([]dml.Result, bool) {
	if !vm.runAsSecureDefaults() || value.Kind != ValueList || len(value.Coll.GetList()) == 0 {
		return nil, false
	}
	results := make([]dml.Result, len(value.Coll.GetList()))
	objectName := ""
	for i, record := range value.Coll.GetList() {
		if record.Kind != ValueObject {
			return nil, false
		}
		canonical, ok := vm.resolveObjectName(record.Type)
		if !ok || (objectName != "" && objectName != canonical) {
			return nil, false
		}
		objectName = canonical
		message := fmt.Sprintf("Access to entity '%s' denied", canonical)
		if vm.currentUserObjectPermission(canonical, "isAccessible") {
			if vm.currentUserObjectPermission(canonical, "isCreateable") ||
				vm.currentUserObjectPermission(canonical, "isUpdateable") ||
				vm.currentUserObjectPermission(canonical, "isDeletable") {
				return nil, false
			}
			message = fmt.Sprintf("DML operation INSERT not allowed on %s", canonical)
		}
		results[i] = dml.Result{Error: message, StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"}
	}
	return results, true
}

// C137_185-191/227-233 and the captured rows capture ordinary flat queries
// scoped by Id. The default_permissions_capture rows also cover unfiltered
// custom-object Database.countQuery calls. COUNT denies entity access;
// projections report a missing object.
func (vm *VM) defaultRunAsSOQLDenial(query soql.Query) error {
	if !vm.runAsSecureDefaults() || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 ||
		(!query.Count && len(query.Aggregates) != 0) || len(query.GroupBy) != 0 || query.Having != nil ||
		len(query.Order) != 0 || query.HasLimit || query.HasOffset || query.ForUpdate ||
		query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" {
		return nil
	}
	unfilteredCustomCount := vm.dynamicSOQLBindRoute == "Database.countQuery" &&
		query.Count && query.Where == nil && vm.ordinaryCustomPermissionObject(query.Object)
	// no_account_read_profile_user (API 67.0): a static SELECT COUNT() FROM
	// Account by a profile without Account access raises the entity denial.
	unfilteredCustomCount = unfilteredCustomCount || query.Count && query.Where == nil && strings.EqualFold(query.Object, "Account")
	// sharing_access_modes d6 rows (API 67.0 and 68.0): static COUNT() and the
	// default Database.countQuery, unfiltered or with one Name equality, on an
	// unreadable custom object or Account raise the same entity denial.
	unfilteredCustomCount = unfilteredCustomCount || (vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == "" || vm.dynamicSOQLBindRoute == "Database.countQuery") &&
		runAsCountDenialShape(query) && (query.Where == nil || strings.EqualFold(query.Where.Field, "Name")) &&
		(vm.ordinaryCustomPermissionObject(query.Object) || strings.EqualFold(query.Object, "Account"))
	if !unfilteredCustomCount {
		where := query.Where
		if where == nil || !strings.EqualFold(where.Field, "Id") || where.Op != "=" || where.Not ||
			len(where.And) != 0 || len(where.Or) != 0 || where.Range || where.Subquery != nil {
			return nil
		}
	}
	for _, field := range query.Fields {
		if !query.Count && strings.ContainsAny(field, ". ()\t\r\n") {
			return nil
		}
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok || vm.currentUserObjectPermission(objectName, "isAccessible") {
		return nil
	}
	if !query.Count {
		if len(query.Fields) < 1 || len(query.Fields) > 3 || !strings.EqualFold(query.Fields[0], "Id") {
			return nil
		}
		definition := vm.Org.Objects[objectName].Definition
		for _, field := range query.Fields[1:] {
			canonical, found := storage.ResolveQueryFieldName(vm.Org, definition, field)
			if !found || definition.Fields[canonical].Type != storage.FieldString {
				return nil
			}
		}
	}
	if query.Count {
		return newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName))
	}
	return newExceptionError("QueryException", vm.deniedObjectMessage(query.Object, objectName))
}

// Native api67leads rows: Database.delete(ids, false) without an access level
// on a readable object that lacks the delete grant returns a DELETE_FAILED row
// for each record, with the statement TypeException's message.
func (vm *VM) defaultRunAsDeleteFailures(value Value) ([]dml.Result, bool) {
	results, handled := vm.defaultRunAsDeleteFailuresUnnoted(value)
	if handled && hasDMLFailures(results) {
		vm.noteDefaultDeleteRows(value, results)
	}
	return results, handled
}

func (vm *VM) defaultRunAsDeleteFailuresUnnoted(value Value) ([]dml.Result, bool) {
	if !vm.runAsSecureDefaults() || value.Kind != ValueList || len(value.Coll.GetList()) == 0 {
		return nil, false
	}
	results := make([]dml.Result, len(value.Coll.GetList()))
	for i, record := range value.Coll.GetList() {
		if record.Kind != ValueObject {
			return nil, false
		}
		objectName, ok := vm.resolveObjectName(record.Type)
		if !ok || !vm.currentUserObjectPermission(objectName, "isAccessible") || vm.currentUserObjectPermission(objectName, "isDeletable") {
			return nil, false
		}
		_, id, _ := objectFieldValue(record, "Id")
		text, _ := idValueText(id)
		results[i] = dml.Result{ID: storage.ID(text), Error: fmt.Sprintf("DML operation DELETE not allowed on %s", objectName), StatusCode: "DELETE_FAILED"}
	}
	return results, true
}

// runAsReadCaseUpdate sends sharing denials on public-read Cases through
// the row-level update path (g2p_case_share_read, APIs 50–68).
func (vm *VM) runAsReadCaseUpdate(op, objectName string) bool {
	return op == "update" && strings.EqualFold(objectName, "Case") && !vm.currentTrigger &&
		vm.explicitRunAsDMLContext() && !vm.currentUserIsCapturedPortalUser() &&
		strings.EqualFold(vm.objectSharingModel("Case"), "Read")
}

// runAsSharingDenialText is the row text for a record the running user cannot
// write through sharing. Native sharing_access_modes d2 and d6_07 rows (runAs
// Standard User, custom objects, APIs 50.0-68.0) and C137_180/208/222/250
// (runAs, Account and a custom object, APIs 59.0-68.0): update reports the
// cross-reference id, delete the object id. Other contexts keep their text.
func (vm *VM) runAsSharingDenialText(op, objectName string, id storage.ID) (string, bool) {
	if op == "delete" && storage.PermissionableStandardObject(objectName) && !storage.IsOwnerBackedObject(objectName) && vm.projectPermissionsApply() {
		return runAsObjectIDDenial, true
	}
	if !vm.runAsReadCaseUpdate(op, objectName) && !vm.externalStandardUpdate(op, objectName) {
		if !vm.explicitRunAsDMLContext() ||
			!(hasSuffixFold(objectName, "__c") || strings.EqualFold(objectName, "Account")) ||
			!vm.runAsObjectDenialAtVersion(vm.currentSourceExecutionPolicy().APIVersion, objectName) {
			return "", false
		}
	}
	switch op {
	case "update":
		text := string(id)
		if len(text) > 15 {
			text = text[:15]
		}
		return runAsCrossReferenceDenial + text, true
	case "delete":
		return runAsObjectIDDenial, true
	}
	return "", false
}

// hidden_record_grid captures this status for non-owner updates of private
// custom records that predate the test. Rows created by the test keep the
// cross-reference status.
func (vm *VM) persistedUpdateUsesReadOnlyStatus(record storage.Record) bool {
	if !vm.explicitRunAsDMLContext() || !vm.testContext.SeeAllData {
		return false
	}
	switch vm.currentSourceExecutionPolicy().APIVersion {
	case "62.0", "66.0", "67.0":
		_, persisted := vm.testPrivateRecordBaseline[record.Object][record.ID]
		return persisted
	default:
		return false
	}
}

const (
	runAsCrossReferenceDenial = "insufficient access rights on cross-reference id: "
	runAsObjectIDDenial       = "insufficient access rights on object id"
)

func isRunAsSharingDenialText(text string) bool {
	return strings.HasPrefix(text, runAsCrossReferenceDenial) || text == runAsObjectIDDenial
}

func (vm *VM) runAsCustomSharingDenial(op, objectName string, row dml.Result) bool {
	if !vm.explicitRunAsDMLContext() || !vm.ordinaryCustomPermissionObject(objectName) {
		return false
	}
	switch op {
	case "update":
		return row.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" && strings.HasPrefix(row.Error, runAsCrossReferenceDenial)
	case "delete":
		return row.StatusCode == "INSUFFICIENT_ACCESS_OR_READONLY" && row.Error == runAsObjectIDDenial
	}
	return false
}

// explicitRunAsSharingRowFailure reports a captured user-mode update or delete
// of a hidden custom-object record that fails as a DML row (d2 rows).
func (vm *VM) explicitRunAsSharingRowFailure(op, objectName string) bool {
	if !vm.runAsRecordAccessCaptured || (op != "update" && op != "delete") || !hasSuffixFold(objectName, "__c") || !vm.explicitRunAsDMLContext() {
		return false
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	if !apexversion.AtLeast(version, apexversion.MinSourceMajor) || apexversion.Before(version, 62) && !vm.ordinaryCustomPermissionObject(objectName) {
		return false
	}
	permission, _ := userModeDMLPermissions(op)
	return vm.currentUserObjectPermission(objectName, permission)
}

// The legacy d6_*_cntu probes use an unfiltered static COUNT() on an
// unreadable custom object or Account. C137 also covers filtered counts at 59+.
func (vm *VM) explicitRunAsCountDenial(query soql.Query, objectName string) bool {
	if !vm.explicitRunAsDMLContext() || !runAsCountDenialShape(query) {
		return false
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	return apexversion.AtLeast(version, 59) || query.Where == nil && apexversion.AtLeast(version, apexversion.MinSourceMajor) &&
		(strings.EqualFold(objectName, "Account") || vm.ordinaryCustomPermissionObject(objectName))
}

// countClauseDenial refuses the text of a Database.countQuery WITH USER_MODE on an object
// that the user cannot read, as it does a static count.
//
// NATIVE object_permissions_deleted/org.tsv CwTest.deleteOnly istest 62.0, 67.0;
// job_sharing/org.tsv nus, nq, mdtu istest 50.0, 58.0-68.0
func (vm *VM) countClauseDenial(query soql.Query) error {
	if vm.dynamicSOQLBindRoute != "Database.countQuery" || !query.Count || !vm.newRefusals() {
		return nil
	}
	object, ok := vm.resolveObjectName(query.Object)
	if !ok || !vm.explicitRunAsCountDenial(query, object) || vm.currentUserObjectPermission(object, "isAccessible") {
		return nil
	}
	return newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", object))
}

// runAsCountDenialShape is a flat COUNT() with no filter or one positive
// equality on Name or Id: the captured entity-denial shapes.
func runAsCountDenialShape(query soql.Query) bool {
	if !query.Count || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.GroupBy) != 0 || query.Having != nil ||
		len(query.Order) != 0 || query.HasLimit || query.HasOffset || query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" {
		return false
	}
	where := query.Where
	if where == nil {
		return true
	}
	return (strings.EqualFold(where.Field, "Name") || strings.EqualFold(where.Field, "Id")) && where.Op == "=" && !where.Not &&
		len(where.And) == 0 && len(where.Or) == 0 && !where.Range && where.Subquery == nil
}

const accessLevelClauseConflictMessage = "Cannot use the WITH AccessLevel clause in dynamic queries that also specify an access level."

// dynamicAccessLevelClauseConflict returns the errors that come before the
// conflict of a WITH USER_MODE or WITH SYSTEM_MODE clause with an AccessLevel
// argument (accessLevelClauseConflict raises the conflict itself). Anonymous
// SYSTEM_MODE is rejected first, with or without a clause. In runAs, for flat
// queries at API 50 and later, Database.query and queryWithBinds first check a
// selected field the user cannot read: under a USER_MODE clause the
// QueryException lists it, under a SYSTEM_MODE clause with a USER_MODE argument
// the QueryException has no inaccessible map (sharing_access_modes u3 and
// sharing_access_follow f_u3; the int5 bucket c00d486db9 and the SamFollow
// scratch recaptures extend them down to API 50). A child projection with WITH
// USER_MODE follows the same order (R4G2-3).
func (vm *VM) dynamicAccessLevelClauseConflict(route, queryText string, accessLevel Value) (error, bool) {
	runAs := vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth
	anonymous := vm.testContext == nil && vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger
	version := vm.currentSourceExecutionPolicy().APIVersion
	if vm.Org == nil || (!runAs && !(anonymous && route == "Database.query")) ||
		!isDatabaseAccessLevelValue(accessLevel) || accessLevelPermissionSetID(accessLevel) != "" {
		return nil, false
	}
	if (!runAs || !apexversion.AtLeast(version, 50)) &&
		(route != "Database.query" || !strings.Contains(queryText, "(") || !apexversion.AtLeast(version, 50)) {
		return nil, false
	}
	query, err := vm.parseSOQLAt(queryText)
	if err != nil {
		return nil, false
	}
	clause := strings.ToUpper(strings.TrimSpace(query.SecurityMode))
	argument := databaseAccessLevelSecurityMode(accessLevel)
	if route == "Database.query" && len(query.ChildQueries) != 0 {
		if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
			return err, true
		}
		if clause == "USER_MODE" && (argument == "USER_MODE" || argument == "SYSTEM_MODE") {
			return vm.enforceSOQLSecurity(query, ""), true
		}
		return nil, false
	}
	if !runAs || !apexversion.AtLeast(version, 50) ||
		(clause != "USER_MODE" && clause != "SYSTEM_MODE") || (clause == "SYSTEM_MODE" && argument != "USER_MODE") {
		return nil, false
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok || !vm.currentUserObjectPermission(objectName, "isAccessible") || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 {
		return nil, false
	}
	var denied []string
	for _, field := range query.Fields {
		if strings.ContainsAny(field, ". ()") {
			return nil, false
		}
		canonical := vm.resolveSObjectFieldName(objectName, field)
		if strings.EqualFold(canonical, "Id") {
			continue
		}
		if !vm.currentUserFieldPermission(objectName, canonical, "isAccessible") {
			denied = append(denied, canonical)
		}
	}
	if len(denied) == 0 {
		return nil, false
	}
	if clause == "USER_MODE" {
		return userModeFieldException(objectName, denied, false), true
	}
	return newExceptionError("QueryException", soql.MissingColumnMessage(denied[0], objectName)), true
}
