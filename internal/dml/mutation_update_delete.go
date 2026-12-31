package dml

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/glade-sh/glade/internal/storage"
)

func capturedPurgeVersion(api string) bool {
	return api == "67.0" || api == "68.0"
}

// IsPurgedUpdateTarget distinguishes a purged ID from one never created in
// the captured publisher and subscriber Future at APIs 67 and 68.
func IsPurgedUpdateTarget(object storage.ObjectState, id storage.ID, api string) bool {
	return capturedPurgeVersion(api) && object.PurgedIDs[storage.IDIdentityKey(id)]
}

func (e *Engine) updateOne(record storage.Record) error {
	return e.updateOneWithInput(record, updateInput{})
}

type updateInput struct {
	generatedContactRelation bool
	productConflict          bool
	ordinaryUpdate           bool
	upsert                   bool
}

// Prepare the target before classifying a missing Id. An invalid object
// or field can fail before the identity check.
func (e *Engine) prepareUpdateRecord(objectName string, definition *storage.ObjectDefinition, record *storage.Record) error {
	if storage.IsCustomMetadataDefinition(*definition) {
		return customMetadataReadOnlyError(objectName)
	}
	*definition = e.writeDefinition(objectName, *definition)
	normalized, err := canonicalizeRecord(e.Org.Namespace, *definition, objectName, *record)
	if err != nil {
		return err
	}
	NormalizeTextWrites(*definition, e.Org.Namespace, &normalized, "")
	normalizeNameFields(objectName, *definition, &normalized)
	if normalized.ID == "" {
		return errUpdateRequiresID
	}
	*record = normalized
	return nil
}

func (e *Engine) updateOneWithInput(record storage.Record, input updateInput) (updateErr error) {
	object, objectName, err := e.object(record.Object)
	if err != nil {
		return err
	}
	_, suppliedAccountName := record.GetField("Name")
	suppliedAccountName = suppliedAccountName || record.HasExplicitNull("Name")
	liveDefinition := object.Definition
	nullsFromFields := explicitNullsFromFieldValues(record)
	if err := e.prepareUpdateRecord(objectName, &object.Definition, &record); err != nil {
		return err
	}
	var direct storage.Value
	var setDirect bool
	if input.generatedContactRelation && objectName == accountContactRelation {
		direct, setDirect = record.Fields["IsDirect"]
		delete(record.Fields, "IsDirect")
		delete(record.ExplicitNulls, "IsDirect")
	}
	applyUpdateNullRecordTypeDefault(object.Definition, &record)
	if err := prepareFieldWriteabilityCheck(object.Definition, e.Org.Namespace, &record, record.Fields, false); err != nil {
		return err
	}
	if err := e.validateObjectID(object.Definition, record); err != nil {
		return err
	}
	storedID, existing, ok := storage.LookupRecordByID(object.Records, record.ID)
	if (!ok || existing.System.IsDeleted) && e.Options.ExplicitUserMode && !e.Options.AllowUpdateDeleted {
		// A competing delete or purge committed after the statement read
		// its target (g2p_event_overlap).
		if _, prior, found := storage.LookupRecordByID(e.PriorRecords, record.ID); found && !prior.System.IsDeleted {
			return dmlErrorf("INVALID_ID_FIELD", nil, "invalid record id")
		}
	}
	if !ok {
		if e.ToolingExecuteAnonymous && IsPurgedUpdateTarget(object, record.ID, e.SourceAPIVersion) {
			return dmlErrorf("ENTITY_IS_DELETED", nil, "entity is deleted")
		}
		return fmt.Errorf("dml: record %s does not exist", record.ID)
	}
	if existing.System.IsDeleted && !e.Options.AllowUpdateDeleted {
		return dmlError{code: "ENTITY_IS_DELETED", message: "entity is deleted", rowDeleted: true}
	}
	if err := e.validateApexRecordTypeUpdate(object.Definition, record, existing); err != nil {
		return err
	}
	// Before triggers see false, but neither update nor upsert deactivates a partner.
	// NATIVE partner_trigger_input/org.tsv:2-5 and partner_upserts/org.tsv:6-9.
	if objectName == "Account" && e.Options.ApexKeepsPartnerActivation {
		if flag := record.Fields["IsPartner"]; flag.Kind == storage.ValueBoolean && !flag.Boolean && e.Org.HasFeature("Communities") {
			if active, _ := existing.GetField("IsPartner"); active.Boolean {
				delete(record.Fields, "IsPartner")
			}
		}
	}
	if strings.EqualFold(objectName, "Account") && suppliedAccountName {
		if person, ok := existing.GetField("IsPersonAccount"); ok && person.Kind == storage.ValueBoolean && person.Boolean {
			if record.DMLNameUnassigned() {
				return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{"Name"}, QueriedPersonAccountNameError)
			}
			return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{"Name"}, "Account: bad field names on insert/update call: Name")
		}
	}
	if err := validateBusinessAccountContacts(objectName, object.Definition, record, existing); err != nil {
		return err
	}
	if existing.System.Locked && !e.canEditLockedRecord(objectName) {
		return lockedRecordError()
	}
	if err := e.validatePersonAccountCustomFieldWrites(record, existing); err != nil {
		return err
	}
	if err := validateWorkOrderLineProductWrite(record, &existing, input.productConflict); err != nil {
		return err
	}
	revoked, _ := record.GetField("IsRevoked")
	revokingAssignment := objectName == "PermissionSetAssignment" && revoked.Boolean
	if e.Options.AnonymousAssignmentRevoke && revokingAssignment {
		// Revocation leaves the stored grantee and permission source intact.
		for _, name := range []string{"AssigneeId", "PermissionSetId", "PermissionSetGroupId"} {
			delete(record.Fields, name)
			delete(record.ExplicitNulls, name)
		}
	}
	stripUnchangedNonUpdateableFields(object.Definition, e.Org.Namespace, &record, existing, nullsFromFields)
	if err := validateFieldWriteability(object.Definition, e.Org.Namespace, record, false); err != nil {
		return err
	}
	stripReadOnlyUpdateFields(object.Definition, e.Org.Namespace, &record)
	if setDirect {
		record.Fields["IsDirect"] = direct
	}
	normalizeUserNameFields(objectName, object.Definition, &record)
	if err := e.checkStoredValues(storedValues{writer: statementWriter, definition: object.Definition, record: &record, existing: []storage.Record{existing}}); err != nil {
		return err
	}
	nameByID(object.Definition, &record)
	if err := validatePermissionSetAPIName(objectName, record); err != nil {
		return err
	}
	if e.Options.ValidateRequestReferences && (input.ordinaryUpdate || input.upsert) {
		if err := e.validateRequestUpdateParents(object.Definition, record, existing); err != nil {
			return err
		}
	}
	if err := e.validateUpdateReferences(object.Definition, record); err != nil {
		return err
	}
	if err := e.validateActiveOwner(object.Definition, record.System.OwnerID, existing.System.OwnerID); err != nil {
		return err
	}
	if err := e.validateUnique(objectName, object.Definition, record, storedID); err != nil {
		return err
	}
	finalRecord := existing.Clone()
	if _, nameSupplied := record.GetField("Name"); nameSupplied || record.HasExplicitNull("Name") {
		finalRecord.HierarchyNameUsesRecordID = false
	}
	if _, ownerSupplied := record.GetField("SetupOwnerId"); ownerSupplied || record.HasExplicitNull("SetupOwnerId") {
		finalRecord.HierarchyNameUsesRecordID = false
	}
	if record.System.OwnerID != "" {
		finalRecord.System.OwnerID = record.System.OwnerID
	}
	overlayUpdateFields(&finalRecord, record, object.Definition, e.Org.Namespace)
	if record.ParentRelationships != nil {
		finalRecord.ParentRelationships = make(map[string]storage.Record, len(record.ParentRelationships))
		for name, parent := range record.ParentRelationships {
			finalRecord.ParentRelationships[name] = parent.Clone()
		}
	}
	if err := e.validateAppointmentBundleUpdate(finalRecord); err != nil {
		return err
	}
	if err := validateServiceResourceReferenceUpdate(record, finalRecord); err != nil {
		return err
	}
	if err := validateOrderAndSellerClear(object.Definition, record, existing, finalRecord); err != nil {
		return err
	}
	if err := e.validateSelfReference(object.Definition, record, existing); err != nil {
		return err
	}
	if err := e.validateRelatedRecordsUpdate(record, existing, finalRecord); err != nil {
		return err
	}
	e.applyRelatedRecordValues(&finalRecord)
	if err := e.validateRequiredUpdate(object.Definition, record, finalRecord); err != nil {
		return err
	}
	if objectName == "ContractLineOutcome" {
		const field = "RecordsetFilterCriteriaId"
		previous, _ := existing.GetField(field)
		if record.HasExplicitNull(field) && idFromStorageValue(previous) != "" {
			return contractLineOutcomeFilterRequiredError(field)
		}
	}
	if err := e.validateFieldServiceRecord(finalRecord, false); err != nil {
		return err
	}
	if err := e.validateBundlePolicyUnique(finalRecord, storedID); err != nil {
		return err
	}
	if err := e.validateWorkOrderLineEntryUpdate(finalRecord, existing); err != nil {
		return err
	}
	if err := validatePersonAccountRequiredFields(objectName, finalRecord); err != nil {
		return err
	}
	finalRecord = storage.WithStoredStatusFlags(e.Org, finalRecord)
	e.applyCaseClosedDate(&finalRecord, &existing)
	e.applyTaskPriorityFlag(&finalRecord)
	e.applyActivityAccountFromWhat(&finalRecord)
	e.applyContractStatusCode(&finalRecord)
	applyOrderStatusCode(object.Definition, &finalRecord)
	e.applyOrderItemDerivedFields(&finalRecord)
	e.applyWorkOrderLineProduct(&finalRecord, &existing)
	e.applyRegulatoryCodeActive(&finalRecord)
	derivedPrice, bothPricesChanged := e.applyOpportunityLineItemDerivedFields(&finalRecord, record, existing)
	if input.ordinaryUpdate && bothPricesChanged {
		return dmlError{code: "INVALID_FIELD", fields: []string{"UnitPrice"},
			message: "Cannot change both 'UnitPrice' and 'TotalPrice' in update call", retryPartialTriggers: true}
	}
	e.applyQuoteLineItemDerivedFields(&finalRecord)
	e.applyQuoteDerivedFields(&finalRecord)
	priorRecord := e.priorRecordForValidation(record.ID, existing)
	if err := e.validateValidationRules(objectName, object.Definition, finalRecord, &priorRecord, false); err != nil {
		return err
	}
	if err := e.validateLookupFilters(object.Definition, finalRecord); err != nil {
		return err
	}
	if err := e.enforceDuplicateRulesOnUpdate(finalRecord, priorRecord); err != nil {
		return err
	}
	relationChanges, err := e.contactRelationChanges(existing, finalRecord)
	if err != nil {
		return err
	}
	_, hasPrivateShares := privateOwnerShareObject(e.Org, object.Definition)
	needsRollback := hasPrivateShares || !e.DeferAutomation && hasObjectAutomation(object.Definition)
	var rollback *SaveAttempt
	if e.PendingContactRelations == nil && (relationChanges.Former.Operation != "" || relationChanges.Primary.Operation != "") {
		finish := e.beginDMLTransaction(needsRollback || !storage.StandardObjectPrepared(e.Org, accountContactRelation), true)
		defer func() { updateErr = finish(updateErr) }()
	} else {
		rollback = e.beginRollbackPoint(needsRollback)
		if rollback != nil {
			defer rollback.Keep()
		}
	}
	object.Definition = liveDefinition
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
		object = e.Org.Objects[objectName]
		storedID, existing, _ = storage.LookupRecordByID(object.Records, record.ID)
	}
	if existing.Fields == nil {
		existing.Fields = make(map[string]storage.Value)
	}
	if existing.ExplicitNulls == nil {
		existing.ExplicitNulls = make(map[string]bool)
	}
	stamp := e.systemTimestamp()
	oldRecord := existing.Clone()
	existing.ForgetChangedClearedLookups(record)
	existing.System.OwnerID = finalRecord.System.OwnerID
	existing.HierarchyNameUsesRecordID = finalRecord.HierarchyNameUsesRecordID
	existing.InsertDefaults = finalRecord.InsertDefaults
	for field, value := range record.Fields {
		deleteCaseInsensitiveFieldAlias(object.Definition, e.Org.Namespace, existing.Fields, field)
		deleteCaseInsensitiveNullAlias(object.Definition, e.Org.Namespace, existing.ExplicitNulls, field)
		existing.Fields[field] = value.Clone()
		delete(existing.ExplicitNulls, field)
	}
	for field, isNull := range record.ExplicitNulls {
		if isNull {
			deleteCaseInsensitiveFieldAlias(object.Definition, e.Org.Namespace, existing.Fields, field)
			deleteCaseInsensitiveNullAlias(object.Definition, e.Org.Namespace, existing.ExplicitNulls, field)
			delete(existing.Fields, field)
			existing.ExplicitNulls[field] = true
		}
	}
	existing = storage.WithStoredStatusFlags(e.Org, existing)
	e.applyCaseClosedDate(&existing, &oldRecord)
	e.applyTaskPriorityFlag(&existing)
	e.applyActivityAccountFromWhat(&existing)
	e.applyContractStatusCode(&existing)
	applyOrderStatusCode(object.Definition, &existing)
	e.applyRelatedRecordValues(&existing)
	stripStoredCalculatedFields(object.Definition, &existing)
	e.applyOrderItemDerivedFields(&existing)
	e.applyWorkOrderLineProduct(&existing, &oldRecord)
	if derivedPrice != "" {
		existing.Fields[derivedPrice] = finalRecord.Fields[derivedPrice]
	}
	e.applyQuoteLineItemDerivedFields(&existing)
	e.applyQuoteDerivedFields(&existing)
	materializeEmailMessageName(&existing)
	e.applyFeedLastEditor(object.Definition, &existing, oldRecord)
	if len(existing.FeedItemBodySegments) != 0 {
		priorBody, hadBody := oldRecord.GetField("Body")
		body, hasBody := existing.GetField("Body")
		if hadBody != hasBody || hasBody && !storage.ValuesEqual(priorBody, body) {
			existing.FeedItemBodySegments = nil
		}
	}
	existing.System.LastModifiedDate = stamp
	existing.System.SystemModstamp = stamp
	existing.System.LastModifiedByID = e.systemUserID()
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate(objectName, storedID, oldRecord)
	}
	existing.ClearDMLNameUnassigned()
	object.PutRecord(storedID, existing)
	e.Org.Objects[objectName] = object
	if objectName == "ContentVersion" {
		if privacy, ok := record.GetField("SharingPrivacy"); ok {
			e.syncLatestContentVersionPrivacy(existing, privacy)
		}
	}
	e.removeUniqueIndexRecord(objectName, object.Definition, oldRecord)
	e.addUniqueIndexRecord(objectName, object.Definition, existing)
	e.rollUp(objectName, oldRecord, finalRecord, false)
	e.refreshActivityAccounts(objectName, object.Definition, storedID, oldRecord, existing)
	if objectName == "Contract" {
		e.moveContractOrders(oldRecord, existing)
	}
	if err := e.deleteMovedOpportunityPartners(oldRecord, existing); err != nil {
		if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
			return rollbackErr
		}
		return err
	}
	if !storage.IDsEqual(oldRecord.System.OwnerID, existing.System.OwnerID) {
		e.removeManualSharesOnTransfer(object.Definition, storedID, existing.System.OwnerID)
		if err := e.reconcilePrivateOwnerShares(objectName, storedID); err != nil {
			if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
				return rollbackErr
			}
			return err
		}
	}
	if objectName == "Contact" {
		e.removeReparentedPortalShares(oldRecord, existing)
	}
	if syncPersonContactAfterUpdate(objectName) {
		if err := e.syncPersonContact(existing); err != nil {
			if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
				return rollbackErr
			}
			return err
		}
	}
	if err := e.applyContactRelationChanges(storedID, relationChanges); err != nil {
		return err
	}
	if !e.DeferAutomation {
		e.flushActivityRefresh()
		if err := e.withPriorRecordForAutomation(storedID, oldRecord, func() error {
			_, err := e.ApplyAutomation(objectName, storedID, record)
			return err
		}); err != nil {
			if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
				return rollbackErr
			}
			return err
		}
	}
	if e.ChangeObserver != nil {
		e.ChangeObserver("UPDATE", oldRecord, e.Org.Objects[objectName].Records[storedID])
	}
	return nil
}

func overlayUpdateFields(target *storage.Record, record storage.Record, definition storage.ObjectDefinition, namespace string) {
	if target.Fields == nil {
		target.Fields = make(map[string]storage.Value)
	}
	if target.ExplicitNulls == nil {
		target.ExplicitNulls = make(map[string]bool)
	}
	for field, value := range record.Fields {
		deleteCaseInsensitiveFieldAlias(definition, namespace, target.Fields, field)
		deleteCaseInsensitiveNullAlias(definition, namespace, target.ExplicitNulls, field)
		target.Fields[field] = value.Clone()
		delete(target.ExplicitNulls, field)
		delete(target.InsertDefaults, field)
	}
	for field, isNull := range record.ExplicitNulls {
		if isNull {
			deleteCaseInsensitiveFieldAlias(definition, namespace, target.Fields, field)
			deleteCaseInsensitiveNullAlias(definition, namespace, target.ExplicitNulls, field)
			delete(target.Fields, field)
			target.ExplicitNulls[field] = true
			delete(target.InsertDefaults, field)
		}
	}
}

func (e *Engine) priorRecordForValidation(id storage.ID, fallback storage.Record) storage.Record {
	if e != nil && e.PriorRecords != nil && id != "" {
		if _, prior, ok := storage.LookupRecordByID(e.PriorRecords, id); ok {
			return prior.Clone()
		}
	}
	return fallback.Clone()
}

func (e *Engine) withPriorRecordForAutomation(id storage.ID, prior storage.Record, fn func() error) error {
	if e == nil || id == "" {
		return fn()
	}
	if e.PriorRecords == nil {
		e.PriorRecords = map[storage.ID]storage.Record{id: prior.Clone()}
		defer func() {
			e.PriorRecords = nil
		}()
		return fn()
	}
	if _, _, ok := storage.LookupRecordByID(e.PriorRecords, id); ok {
		return fn()
	}
	e.PriorRecords[id] = prior.Clone()
	defer delete(e.PriorRecords, id)
	return fn()
}

func stripStoredCalculatedFields(definition storage.ObjectDefinition, record *storage.Record) {
	if record == nil || record.Fields == nil {
		return
	}
	for field := range record.Fields {
		fieldDef, ok := definition.Fields[field]
		if !ok {
			continue
		}
		if isFormulaBackedField(fieldDef) && !quoteRollupField(record.Object, field) {
			delete(record.Fields, field)
		}
	}
}

func isFormulaBackedField(field storage.Field) bool {
	return field.Type == storage.FieldCalculated || strings.TrimSpace(field.Formula) != ""
}

func isCalculatedOrSummaryField(field storage.Field) bool {
	return field.Type == storage.FieldSummary || isFormulaBackedField(field)
}

// Native feed body edits store the acting user in the LastEditById lookup.
func (e *Engine) applyFeedLastEditor(definition storage.ObjectDefinition, record *storage.Record, before storage.Record) {
	var bodyField string
	switch record.Object {
	case "FeedItem":
		bodyField = "Body"
	case "FeedComment":
		bodyField = "CommentBody"
	default:
		return
	}
	body, _ := record.GetField(bodyField)
	oldBody, _ := before.GetField(bodyField)
	if body.Kind == oldBody.Kind && body.String == oldBody.String {
		return
	}
	if field, ok := storage.ResolveFieldName(definition, e.Org.Namespace, "LastEditById"); ok {
		deleteCaseInsensitiveFieldAlias(definition, e.Org.Namespace, record.Fields, field)
		record.Fields[field] = storage.IDValue(e.systemUserID())
		deleteExplicitNull(record.ExplicitNulls, field)
	}
}

func (e *Engine) deleteOne(record storage.Record) error {
	return e.deleteOneWithContext(record, nil)
}

func (e *Engine) deleteOneWithContext(record storage.Record, ctx *deleteContext) error {
	object, objectName, err := e.object(record.Object)
	if err != nil {
		return err
	}
	if storage.IsCustomMetadataDefinition(object.Definition) {
		return customMetadataReadOnlyError(objectName)
	}
	if record.ID == "" {
		return fmt.Errorf("dml: delete requires id")
	}
	if err := e.validateObjectID(object.Definition, record); err != nil {
		return err
	}
	storedID, stored, ok := storage.LookupRecordByID(object.Records, record.ID)
	if !ok && materializedDMLObject(objectName) == accountPartnerObject {
		reverse, found := e.reversePartnerOf(record.ID)
		if !found {
			return missingPartnerDeleteError()
		}
		storedID, stored, ok = storage.LookupRecordByID(object.Records, reverse)
	}
	if (!ok || stored.System.IsDeleted) && storage.KeepsNoDeletedRow(objectName) {
		return missingSetupRowDeleteError(objectName)
	}
	if !ok {
		return fmt.Errorf("dml: record %s does not exist", record.ID)
	}
	if stored.System.IsDeleted {
		return dmlErrorf("ENTITY_IS_DELETED", nil, "entity is deleted")
	}
	if stored.System.Locked && !e.canEditLockedRecord(objectName) {
		return lockedRecordError()
	}
	seen := make(map[string]bool)
	if !hasActiveBeforeDeleteFlow(object.Definition) && len(e.cascadeDeleteRelations(objectName, ctx)) == 0 && e.linkedEmailTask(stored) == "" {
		return e.deleteRecord(objectName, storedID, seen, ctx, nil)
	}
	if ctx == nil {
		// The references as they were before the cascade: a child that is deleted
		// already still restricts the delete of another.
		ctx = e.buildDeleteContext()
	}
	// A Flow can write records before rejecting the delete, and a child can
	// reject a cascade after the parent has changed. Roll back the entire row.
	var publish func(bool)
	if e.ChangeObserver != nil && e.ChangeCheckpoint == nil {
		publish = e.bufferChanges()
	}
	finish := e.beginDMLTransaction(false, true)
	var restoreHostEffects func()
	if e.DeleteSideEffectCheckpoint != nil {
		restoreHostEffects = e.DeleteSideEffectCheckpoint()
	}
	refreshes := 0
	if ctx != nil {
		refreshes = ctx.referenceRefreshes
	}
	err = finish(e.deleteRecord(objectName, storedID, seen, ctx, nil))
	if err != nil {
		if restoreHostEffects != nil {
			restoreHostEffects()
		}
		if ctx != nil && ctx.referenceRefreshes != refreshes {
			// An index refreshed inside a cascade may reflect effects the row rolled back.
			for relation := range ctx.referenceIndex {
				ctx.referenceIndex[relation] = e.referenceIndexForRelation(relation, nil)
			}
		}
	}
	if publish != nil {
		publish(err == nil)
	}
	return err
}

type cascadeDeleteParent struct {
	object string
	id     storage.ID
}

func (e *Engine) deleteRecord(objectName string, id storage.ID, seen map[string]bool, ctx *deleteContext, cascadeParent *cascadeDeleteParent) error {
	key := objectName + ":" + string(id)
	if seen[key] {
		return nil
	}
	seen[key] = true
	object := e.Org.Objects[objectName]
	storedID, stored, ok := storage.LookupRecordByID(object.Records, id)
	if !ok {
		return fmt.Errorf("dml: record %s does not exist", id)
	}
	if stored.System.IsDeleted {
		return dmlErrorf("ENTITY_IS_DELETED", nil, "entity is deleted")
	}
	if err := e.validateDeleteTarget(objectName, id, storedID, seen, ctx, cascadeParent); err != nil {
		return err
	}
	// A record that goes with another one runs no flows, as it runs no triggers.
	// NATIVE delete_flow_order/org.tsv FoCascadeTest and delete_flow_order_more/org.tsv
	// Gra_*, Lkc_* istest 50.0 62.0 67.0 68.0. Apex saved before API 50 keeps the
	// answer of v0.5.4, which ran them.
	alone := cascadeParent == nil || e.EarlierRefusalsOnly
	if alone && hasActiveBeforeDeleteFlow(object.Definition) && (ctx == nil || !ctx.flowDone[storedID]) {
		if err := e.applyBeforeDeleteFlowsWithReferences(objectName, stored, ctx); err != nil {
			return err
		}
		if err := e.validateDeleteTarget(objectName, id, storedID, seen, ctx, cascadeParent); err != nil {
			return err
		}
	}
	object = e.Org.Objects[objectName]
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
		object = e.Org.Objects[objectName]
		storedID, stored, _ = storage.LookupRecordByID(object.Records, id)
	}
	stamp := e.systemTimestamp()
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate(objectName, storedID, stored)
	}
	stored.System.IsDeleted = true
	stored.System.RecycleBinEmptied = false
	if cascadeParent == nil {
		stored.System.CascadeDeletedByObject = ""
		stored.System.CascadeDeletedByID = ""
	} else {
		stored.System.CascadeDeletedByObject = cascadeParent.object
		stored.System.CascadeDeletedByID = cascadeParent.id
	}
	// Both halves of a partner pair refer to the deleted parent, so its own
	// cascade reaches each of them. They stay in the recycle bin with it, and
	// come back without the reference to each other.
	partner := materializedDMLObject(objectName) == accountPartnerObject
	withParent := cascadeParent != nil && materializedDMLObject(cascadeParent.object) != accountPartnerObject
	if partner && withParent {
		stored = stored.Clone()
		delete(stored.Fields, "ReversePartnerId")
	}
	stored.System.LastModifiedDate = stamp
	stored.System.SystemModstamp = stamp
	stored.System.LastModifiedByID = e.systemUserID()
	writeToken, _ := object.RecordsToken()
	object.PutRecord(storedID, stored)
	e.Org.Objects[objectName] = object
	if objectName == "Product2" {
		written, _ := object.RecordsToken()
		ctx.carryProductWrite(writeToken, written)
	}
	e.removeUniqueIndexRecord(objectName, object.Definition, stored)
	e.rollUp(objectName, stored, storage.Record{}, false)
	e.clearDeletedParentReferences(objectName, storedID, ctx)
	if err := e.cascadeDeleteChildren(objectName, storedID, seen, ctx); err != nil {
		return err
	}
	if task := e.linkedEmailTask(stored); task != "" {
		if err := e.deleteRecord("Task", task, seen, ctx, &cascadeDeleteParent{object: objectName, id: storedID}); err != nil {
			return err
		}
	}
	if partner && !withParent {
		reverse := fieldServiceReference(stored, "ReversePartnerId")
		if _, other, found := storage.LookupRecordByID(e.Org.Objects[objectName].Records, reverse); found && !other.System.IsDeleted {
			if err := e.deleteRecord(objectName, reverse, seen, ctx, &cascadeDeleteParent{object: objectName, id: storedID}); err != nil {
				return err
			}
		}
		e.purgePartner(storedID)
	}
	if objectName == "PermissionSetGroupComponent" {
		e.markPermissionSetGroupComponentChanged(stored)
	}
	if storage.RemovesDeletedRow(objectName) {
		e.removeDeletedRow(objectName, storedID)
	}
	if e.ChangeObserver != nil {
		e.ChangeObserver("DELETE", stored, storage.Record{})
	}
	return nil
}

func hasActiveBeforeDeleteFlow(definition storage.ObjectDefinition) bool {
	return slices.ContainsFunc(definition.FlowRules, func(rule storage.FlowRule) bool {
		return activeFlowForTrigger(rule, beforeDeleteFlowTrigger)
	})
}

func (e *Engine) validateDeleteTarget(objectName string, id, storedID storage.ID, seen map[string]bool, ctx *deleteContext, cascadeParent *cascadeDeleteParent) error {
	// Line-item diagnostics apply to explicitly deleted products and entries.
	// Cascade children follow their relationship metadata.
	if cascadeParent == nil && (objectName == "Product2" || objectName == "PricebookEntry") {
		if err := e.validateProductDeleteChildren(objectName, storedID, ctx); err != nil {
			return err
		}
	}
	if cascadeParent == nil {
		if err := e.validateSetupRowUnused(objectName, storedID); err != nil {
			return err
		}
	}
	return e.validateDeleteReferences(objectName, id, seen, ctx, cascadeParent)
}

// upsertTarget is the row an upsert saves. ID names the match of an update.
type upsertTarget struct {
	storage.Record
	create  bool
	field   string // the external key that was compared, if any
	key     UpsertKey
	matches []storage.ID // the records with that key
}

func (e *Engine) upsertByExternalID(record storage.Record, externalIDField string, statementStamp *string, singleRecord bool, pricebookConflicts map[storage.ID]struct{}, check WriteAccess, key KeyAccess) (storage.ID, bool, error) {
	target, err := e.resolveUpsert(record, externalIDField, check, key)
	if err != nil {
		return "", target.create, err
	}
	if target.create {
		// The native rows cover a single record. Preserve the existing behavior
		// for multi-record custom-key upserts until their semantics are captured.
		if target.field != "" && !singleRecord {
			id, err := e.insertOneWithInput(target.Record, nil, insertInput{upsert: true, workOrdersMissingPricebook: pricebookConflicts})
			return id, true, err
		}
		id, err := e.insertUpsertID(target.Record, statementStamp, target.field != "", pricebookConflicts)
		return id, true, err
	}
	if err := e.updateUpsert(target); err != nil {
		return "", false, err
	}
	return target.ID, false, nil
}

// A request can arrive with the Id already matched before its triggers ran.
// Both paths check the parents of the row the triggers leave for the save.
func (e *Engine) updateUpsert(target upsertTarget) error {
	if target.field == "" {
		if err := e.validateUpsertIDReference(target.Record); err != nil {
			return err
		}
	}
	return e.updateOneWithInput(target.Record, updateInput{upsert: true})
}

// resolveUpsert finds out whether a row without an Id is new or an update, and
// checks the caller's access to it. It saves nothing.
func (e *Engine) resolveUpsert(record storage.Record, externalIDField string, check WriteAccess, key KeyAccess) (upsertTarget, error) {
	object, objectName, err := e.object(record.Object)
	if err != nil {
		return upsertTarget{}, err
	}
	if storage.IsCustomMetadataDefinition(object.Definition) {
		return upsertTarget{}, customMetadataReadOnlyError(objectName)
	}
	onlySpaces := keyOfSpaces(object.Definition, e.Org.Namespace, record, externalIDField)
	record, err = canonicalizeRecord(e.Org.Namespace, object.Definition, objectName, record)
	if err != nil {
		return upsertTarget{}, err
	}
	if onlySpaces {
		return upsertTarget{Record: record, create: true}, check.denial("insert", record)
	}
	if isExplicitIDUpsertField(object.Definition, e.Org.Namespace, externalIDField) {
		record = recordWithExplicitIDField(object.Definition, e.Org.Namespace, record)
		if record.ID == "" {
			return upsertTarget{Record: record, create: true}, check.denial("insert", record)
		}
		return upsertTarget{Record: record}, check.denial("update", withSubmittedOwner(record))
	}
	field, value, ok, err := upsertExternalID(object.Definition, e.Org.Namespace, record, externalIDField, e.Options.AllowApexIDLookupUpsert)
	if err != nil {
		return upsertTarget{}, err
	}
	if !ok {
		return upsertTarget{Record: record, create: true}, check.denial("insert", record)
	}
	if err := validateUpsertTextExternalIDLength(objectName, field, object.Definition.Fields[field], value); err != nil {
		return upsertTarget{}, err
	}
	upsertKey := NewUpsertKey(field, object.Definition.Fields[field], value)
	var matches []storage.ID
	if !e.Options.UpsertRowsAreNew && !upsertKey.Blank() {
		matches = upsertKey.Matches(object, 0)
	}
	target := upsertTarget{Record: record, field: field, key: upsertKey, matches: matches}
	if key != nil {
		if failure := key(objectName, field, matches); failure != nil {
			return target, dmlError{code: failure.StatusCode, message: failure.Message, fields: failure.Fields}
		}
	}
	if len(matches) > 1 {
		return target, dmlErrorf("DUPLICATE_EXTERNAL_ID", []string{field}, "dml: external id %s.%s matched multiple records", objectName, field)
	}
	if len(matches) == 0 {
		target.create = true
		upsertKey.SetOn(&target.Record, nil)
		return target, check.denial("insert", record)
	}
	target.ID = matches[0]
	stored := object.Records[target.ID]
	upsertKey.SetOn(&target.Record, &stored)
	return target, check.denial("update", withSubmittedOwner(target.Record))
}

// keyOfSpaces reports a key that is given and has no text: the row is a new record without
// it. Apex refuses the row before it comes here.
// NATIVE upsert_key_match/rest-org.tsv *.spaces 50.0 62.0
func keyOfSpaces(definition storage.ObjectDefinition, namespace string, record storage.Record, externalIDField string) bool {
	name, ok := storage.ResolveFieldName(definition, namespace, externalIDField)
	if !ok || !definition.Fields[name].ExternalID {
		return false
	}
	value, given := record.GetField(name)
	return given && value.Kind == storage.ValueString && value.String != "" && NewUpsertKey(name, definition.Fields[name], value).Blank()
}

// withSubmittedOwner gives the access check the OwnerId the caller sent.
// Canonicalizing moved it into the system fields, where no check looks.
func withSubmittedOwner(record storage.Record) storage.Record {
	if record.System.OwnerID == "" {
		return record
	}
	record.Fields = maps.Clone(record.Fields)
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value, 1)
	}
	record.Fields["OwnerId"] = storage.IDValue(record.System.OwnerID)
	return record
}

// IsUnmatchedExternalID reports whether a valid incoming key matches no live
// record after applying the same field normalization as DML upsert.
func IsUnmatchedExternalID(object storage.ObjectState, field string, value storage.Value) bool {
	definition := object.Definition.Fields[field]
	return normalizeStoredFieldValue(definition, value).Kind != storage.ValueNull &&
		validateUpsertTextExternalIDLength(object.Definition.APIName, field, definition, value) == nil &&
		len(NewUpsertKey(field, definition, value).Matches(object, 1)) == 0
}

// UpsertTextExternalIDLengthFailure checks an explicit text match key before the
// Apex runtime classifies the row or applies insert and update options.
func UpsertTextExternalIDLengthFailure(objectName, fieldName string, field storage.Field, value storage.Value) (Result, bool) {
	err := validateUpsertTextExternalIDLength(objectName, fieldName, field, value)
	if err == nil {
		return Result{}, false
	}
	return resultFromError("", err), true
}

func validateUpsertTextExternalIDLength(objectName, fieldName string, field storage.Field, value storage.Value) error {
	if !field.ExternalID || !isPlainTextWriteField(field) || field.Length <= 0 || value.Kind != storage.ValueString {
		return nil
	}
	key := strings.Trim(value.String, textWriteTrimSet)
	if len(key) <= field.Length {
		return nil
	}
	length := 0
	for _, character := range key {
		length += utf16.RuneLen(character)
	}
	if length <= field.Length {
		return nil
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", nil, "Specified External ID for %s in entity %s value length is %d which exceeds maximum field length of %d", fieldName, objectName, length, field.Length)
}

func (e *Engine) insertUpsertID(record storage.Record, statementStamp *string, capturedRulesOnly bool, pricebookConflicts map[storage.ID]struct{}) (storage.ID, error) {
	previous := e.Options.EnforceDuplicateRules
	previousScope := e.Options.UpsertCapturedInsertRulesOnly
	if e.Options.EnforceUpsertIDInsertDuplicateRules {
		e.Options.EnforceDuplicateRules = true
	}
	e.Options.UpsertCapturedInsertRulesOnly = capturedRulesOnly
	defer func() {
		e.Options.EnforceDuplicateRules = previous
		e.Options.UpsertCapturedInsertRulesOnly = previousScope
	}()
	return e.insertOneWithInput(record, statementStamp, insertInput{upsert: true, workOrdersMissingPricebook: pricebookConflicts})
}

func isExplicitIDUpsertField(definition storage.ObjectDefinition, namespace, fieldName string) bool {
	fieldName = strings.TrimSpace(fieldName)
	if fieldName == "" {
		return false
	}
	if canonical, ok := storage.ResolveFieldName(definition, namespace, fieldName); ok {
		return strings.EqualFold(canonical, "Id")
	}
	return strings.EqualFold(fieldName, "Id")
}

func recordWithExplicitIDField(definition storage.ObjectDefinition, namespace string, record storage.Record) storage.Record {
	if record.ID != "" {
		return record
	}
	for fieldName, value := range record.Fields {
		if !isExplicitIDUpsertField(definition, namespace, fieldName) {
			continue
		}
		if id := idFromStorageValue(value); id != "" {
			record.ID = id
		}
		return record
	}
	return record
}

func (e *Engine) validateUpsertIDReference(record storage.Record) error {
	object, objectName, err := e.object(record.Object)
	if err != nil {
		return err
	}
	record, err = canonicalizeRecord(e.Org.Namespace, object.Definition, objectName, record)
	if err != nil {
		return err
	}
	if err := e.validateObjectID(object.Definition, record); err != nil {
		return err
	}
	storedID, existing, ok := storage.LookupRecordByID(object.Records, record.ID)
	if !ok || existing.System.IsDeleted || storedID == "" {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", []string{"Id"}, "invalid cross reference id")
	}
	return nil
}
