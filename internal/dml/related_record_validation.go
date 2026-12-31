package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// These checks compare a record with the records it refers to. Their order
// and messages come from insert_related_records/org.tsv (50.0 to 68.0, saved
// tests and Execute Anonymous).

const (
	accountPartnerObject materializedDMLObject = "AccountPartner"
	opportunityObject    materializedDMLObject = "Opportunity"
	orderObject          materializedDMLObject = "Order"
	recommendationObject materializedDMLObject = "Recommendation"
	userRoleObject       materializedDMLObject = "UserRole"
	workOrderObject      materializedDMLObject = "WorkOrder"
	workOrderLineObject  materializedDMLObject = "WorkOrderLineItem"
	appointmentObject    materializedDMLObject = "ServiceAppointment"
	liveChatEventObject  materializedDMLObject = "LiveChatTranscriptEvent"

	liveChatTranscriptObject materializedDMLObject = "LiveChatTranscript"
)

// liveAgentObjects need Live Agent for every insert.
var liveAgentObjects = map[materializedDMLObject]bool{
	liveChatVisitorObject:     true,
	"LiveChatTranscript":      true,
	"LiveChatTranscriptEvent": true,
	"LiveAgentSession":        true,
}

// serviceTerritoryLabels names the objects that accept active territories
// only, as the error prints them.
var serviceTerritoryLabels = map[materializedDMLObject]string{
	workOrderObject:     "Work Order",
	workOrderLineObject: "Work Order Line Item",
	appointmentObject:   "Service Appointment",
}

func (e *Engine) validateLiveAgentInsert(record storage.Record) error {
	if !liveAgentObjects[materializedDMLObject(record.Object)] ||
		e.Org.HasFeature(project.UnspecifiedStandardFieldShape) || e.Org.HasFeature("LiveAgentEnabled") {
		return nil
	}
	return dmlErrorf("INSUFFICIENT_ACCESS_OR_READONLY", []string{"Id"}, "You can't create or update this record because Live Agent isn't configured in your org. You can still view and delete existing records.")
}

// validateOptimizerInsert rejects the Salesforce Optimizer records, which an
// org without that app cannot store. No parent can exist either, so any
// supplied parent fails first.
func (e *Engine) validateOptimizerInsert(record storage.Record) error {
	switch materializedDMLObject(record.Object) {
	case orgMetricObject:
		if id := fieldServiceReference(record, "LatestOrgMetricScanSummaryId"); storage.ValidateID(id) == nil {
			if !strings.HasPrefix(string(id), e.Org.Objects[string(orgMetricScanSummaryObject)].Definition.KeyPrefix) {
				return nil // an Id of another object fails the reference check
			}
			return inaccessibleLookupIDError(id)
		}
	case orgMetricScanSummaryObject:
		if fieldServiceReference(record, "OrgMetricId") != "" {
			return bareCrossReferenceError()
		}
	default:
		return nil
	}
	return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil, "Error inserting %s object. OptimizerAppEnabled set to false.", record.Object)
}

// bareMissingReferences are the lookups whose missing target is reported
// without the Id.
var bareMissingReferences = map[materializedDMLObject]map[string]bool{
	workOrderObject:     {"ServiceTerritoryId": true},
	workOrderLineObject: {"WorkOrderId": true, "ParentWorkOrderLineItemId": true},
}

func bareCrossReferenceError() error {
	return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
}

// liveReference returns the record that a lookup of record names.
func (e *Engine) liveReference(record storage.Record, field, object string) (storage.Record, bool) {
	id := fieldServiceReference(record, field)
	if id == "" {
		return storage.Record{}, false
	}
	_, parent, found := storage.LookupRecordByID(e.Org.Objects[object].Records, id)
	return parent, found && !parent.System.IsDeleted
}

// validateServiceTerritoryActive applies to inserts, and to updates that
// change the territory; previous is nil on insert.
func (e *Engine) validateServiceTerritoryActive(record storage.Record, previous *storage.Record) error {
	label, checked := serviceTerritoryLabels[materializedDMLObject(record.Object)]
	if !checked {
		return nil
	}
	if previous != nil && storage.IDsEqual(fieldServiceReference(record, "ServiceTerritoryId"), fieldServiceReference(*previous, "ServiceTerritoryId")) {
		return nil
	}
	territory, found := e.liveReference(record, "ServiceTerritoryId", "ServiceTerritory")
	if !found {
		return nil
	}
	if active, _ := territory.GetField("IsActive"); active.Boolean {
		return nil
	}
	return dmlErrorf("INVALID_FIELD", []string{"ServiceTerritoryId"}, "This Service Territory is inactive. You can only assign %s to active Service Territories.", label)
}

// validateWorkOrderLineParent requires a parent line of the same work order.
// The parent line's own ancestors must not include the line.
func (e *Engine) validateWorkOrderLineParent(record storage.Record) error {
	const field = "ParentWorkOrderLineItemId"
	parent, found := e.liveReference(record, field, "WorkOrderLineItem")
	if !found {
		return nil
	}
	seen := map[storage.ID]bool{}
	for line, more := parent, record.ID != ""; more && !seen[line.ID]; line, more = e.liveReference(line, field, "WorkOrderLineItem") {
		if storage.IDsEqual(line.ID, record.ID) {
			return dmlErrorf("CIRCULAR_DEPENDENCY", []string{field}, "A work order line item can't be its own parent, and can't be both above and below another work order line item in the hierarchy. Select a different parent work order line item, or remove the existing relationship and try again.")
		}
		seen[line.ID] = true
	}
	if storage.IDsEqual(fieldServiceReference(record, "WorkOrderId"), fieldServiceReference(parent, "WorkOrderId")) {
		return nil
	}
	return e.labelledIntegrityError(record.Object, "Parent and child work order line items must be associated with the same work order.", field)
}

func (e *Engine) validateOrderContractAccount(record storage.Record) error {
	account := fieldServiceReference(record, "AccountId")
	contract, found := e.liveReference(record, "ContractId", "Contract")
	if account == "" || !found || storage.IDsEqual(account, fieldServiceReference(contract, "AccountId")) {
		return nil
	}
	return e.labelledIntegrityError(record.Object, "The order's account must match the contract's account.", "ContractId")
}

// moveContractOrders gives the orders of a contract the contract's new account.
func (e *Engine) moveContractOrders(before, after storage.Record) {
	account := fieldServiceReference(after, "AccountId")
	if account == "" || storage.IDsEqual(account, fieldServiceReference(before, "AccountId")) {
		return
	}
	const object = string(orderObject)
	var orders []storage.ID
	for id, order := range e.Org.Objects[object].Records {
		if !order.System.IsDeleted && storage.IDsEqual(fieldServiceReference(order, "ContractId"), after.ID) {
			orders = append(orders, id)
		}
	}
	if len(orders) == 0 {
		return
	}
	storage.EnsureMutableObjectRecords(e.Org, object)
	state := e.Org.Objects[object]
	for _, id := range orders {
		order := state.Records[id]
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(object, id, order)
		}
		order = order.Clone()
		order.Fields["AccountId"] = storage.IDValue(account)
		state.PutRecord(id, order)
	}
	e.Org.Objects[object] = state
	if len(state.Indexes) != 0 {
		storage.RebuildObjectIndexes(e.Org, object)
	}
}

// missingPartnerDeleteError also covers the second row of a pair: deleting the
// first one removed both.
func missingPartnerDeleteError() error {
	return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "id does not exist")
}

// purgePartner removes a deleted partner row. Salesforce keeps none in the
// recycle bin: ALL ROWS does not return it and undelete is refused.
func (e *Engine) purgePartner(id storage.ID) {
	e.removeDeletedRow(string(accountPartnerObject), id)
}

// removeDeletedRow takes a row that is marked as deleted out of its object.
func (e *Engine) removeDeletedRow(object string, id storage.ID) {
	state := e.Org.Objects[object]
	state.DeleteRecord(id)
	e.Org.Objects[object] = state
}

// reversePartnerOf finds the stored half of a pair whose other half is not an
// AccountPartner row.
func (e *Engine) reversePartnerOf(id storage.ID) (storage.ID, bool) {
	for stored, partner := range e.Org.Objects[string(accountPartnerObject)].Records {
		if !partner.System.IsDeleted && storage.IDsEqual(fieldServiceReference(partner, "ReversePartnerId"), id) {
			return stored, true
		}
	}
	return "", false
}

// deleteMovedOpportunityPartners removes the partners of an opportunity whose
// account changed.
func (e *Engine) deleteMovedOpportunityPartners(before, after storage.Record) error {
	if materializedDMLObject(after.Object) != opportunityObject ||
		storage.IDsEqual(fieldServiceReference(before, "AccountId"), fieldServiceReference(after, "AccountId")) {
		return nil
	}
	const object = string(accountPartnerObject)
	var partners []storage.ID
	for id, partner := range e.Org.Objects[object].Records {
		if !partner.System.IsDeleted && storage.IDsEqual(fieldServiceReference(partner, "OpportunityId"), after.ID) {
			partners = append(partners, id)
		}
	}
	slices.Sort(partners)
	for _, id := range partners {
		// Deleting one half of a pair removes the other.
		if _, _, found := storage.LookupRecordByID(e.Org.Objects[object].Records, id); !found {
			continue
		}
		if err := e.deleteOne(storage.Record{Object: object, ID: id}); err != nil {
			return err
		}
	}
	return nil
}

// partnerAccountLabels are missing from the AccountPartner definition, which
// labels both fields "Account ID".
var partnerAccountLabels = map[string]string{
	"AccountFromId": "Account From ID",
	"AccountToId":   "Account To ID",
}

// labelledIntegrityError adds the field labels in Execute Anonymous.
func (e *Engine) labelledIntegrityError(object, message string, fields ...string) error {
	if e.ToolingExecuteAnonymous || e.anonymousApex50To68() {
		labels := make([]string, 0, len(fields))
		for _, name := range fields {
			if label := partnerAccountLabels[name]; label != "" {
				labels = append(labels, label)
			} else if field, found := fieldByName(e.Org.Objects[object].Definition, name); found && field.Label != "" {
				labels = append(labels, field.Label)
			}
		}
		if len(labels) > 0 {
			message += ": " + strings.Join(labels, ", ")
		}
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", fields, "%s", message)
}

// validateForecastUser accepts only a user who holds the role itself, so a
// new role never has one.
func (e *Engine) validateForecastUser(record storage.Record, inserting bool) error {
	id := fieldServiceReference(record, "ForecastUserId")
	if id == "" {
		return nil
	}
	if storage.ValidateID(id) == nil && !strings.HasPrefix(string(id), storage.StandardKeyPrefix("User")) {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"ForecastUserId"}, "User ID: id value of incorrect type: %s", storage.ID18(string(id)))
	}
	if !inserting {
		if user, found := e.liveReference(record, "ForecastUserId", "User"); found && storage.IDsEqual(fieldServiceReference(user, "UserRoleId"), record.ID) {
			return nil
		}
	}
	return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", []string{"ForecastUserId"}, "Forecast manager has the wrong role or is not forecast enabled")
}

// validateRecommendationAction requires the name of a flow in the org, in any
// status. The name is case-sensitive.
func (e *Engine) validateRecommendationAction(record storage.Record) error {
	name := "null"
	if value, _ := record.GetField("Name"); value.Kind == storage.ValueString && value.String != "" {
		name = value.String
	}
	reference, _ := record.GetField("ActionReference")
	if strings.TrimSpace(reference.String) == "" {
		return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"ActionReference"}, "Recommendation '%s' is missing an ActionReference.", name)
	}
	if _, found := e.flowByName(reference.String); !found {
		return dmlErrorf("INVALID_INPUT", []string{"ActionReference"}, "Recommendation '%s' has an invalid ActionReference with name '%s'", name, reference.String)
	}
	return nil
}

func (e *Engine) flowByName(name string) (storage.FlowRule, bool) {
	for _, rules := range [][]storage.FlowRule{e.Org.Metadata.Flows, e.Org.Metadata.FlowDeclarations} {
		for _, rule := range rules {
			if rule.Name == name {
				return rule, true
			}
		}
	}
	for _, object := range e.Org.Objects {
		for _, rule := range object.Definition.FlowRules {
			if rule.Name == name {
				return rule, true
			}
		}
	}
	return storage.FlowRule{}, false
}

// applyRelatedRecordValues fills the empty fields that Salesforce takes from
// the parents on insert and update.
func (e *Engine) applyRelatedRecordValues(record *storage.Record) {
	account := func(target, parentField, parentObject string) {
		if fieldServiceReference(*record, target) != "" {
			return
		}
		parent, _ := e.liveReference(*record, parentField, parentObject)
		if id := fieldServiceReference(parent, "AccountId"); id != "" {
			deleteExplicitNull(record.ExplicitNulls, target)
			record.Fields[target] = storage.IDValue(id)
		}
	}
	switch materializedDMLObject(record.Object) {
	case accountPartnerObject:
		account("AccountFromId", "OpportunityId", "Opportunity")
		if _, set := record.GetField("IsPrimary"); !set {
			record.Fields["IsPrimary"] = storage.BooleanValue(false)
		}
	case orderObject:
		account("AccountId", "ContractId", "Contract")
	case recommendationObject:
		e.applyRecommendationStatus(record)
	}
}

func (e *Engine) applyRecommendationStatus(record *storage.Record) {
	reference, _ := record.GetField("ActionReference")
	if flow, found := e.flowByName(reference.String); found {
		record.Fields["IsActionActive"] = storage.BooleanValue(flow.Active)
	}
}

// insertReversePartner stores the same relationship seen from the other
// account. Each row names the other in ReversePartnerId.
func (e *Engine) insertReversePartner(record storage.Record) error {
	const object = string(accountPartnerObject)
	e.recordJournalSequence(object)
	id, err := e.nextInsertID(object)
	if err != nil {
		return err
	}
	reverse := record.Clone()
	reverse.ID = id
	reverse.Fields["AccountFromId"] = storage.IDValue(fieldServiceReference(record, "AccountToId"))
	reverse.Fields["ReversePartnerId"] = storage.IDValue(record.ID)
	reverse.Fields["IsPrimary"] = storage.BooleanValue(false)
	delete(reverse.Fields, "AccountToId")
	delete(reverse.Fields, "Role")
	if role := e.reversePartnerRole(record); role != "" {
		reverse.Fields["Role"] = storage.StringValue(role)
	}
	if from := fieldServiceReference(record, "AccountFromId"); from != "" {
		reverse.Fields["AccountToId"] = storage.IDValue(from)
	}
	state := e.Org.Objects[object]
	if _, stored, found := storage.LookupRecordByID(state.Records, record.ID); found {
		stored = stored.Clone()
		stored.Fields["ReversePartnerId"] = storage.IDValue(id)
		state.PutRecord(record.ID, stored)
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordInsert(object, id)
	}
	state.PutRecord(id, reverse)
	e.Org.Objects[object] = state
	e.RecordCreations.Record(id)
	if fieldServiceReference(record, "AccountFromId") == "" {
		// A partner of an opportunity without an account is not an
		// AccountPartner row. Only the reverse row is, and it names this Id.
		e.purgePartner(record.ID)
	}
	return nil
}

// reversePartnerRole reads the role that the other account has.
func (e *Engine) reversePartnerRole(record storage.Record) string {
	role, _ := record.GetField("Role")
	if role.String == "" {
		return ""
	}
	for _, setup := range e.Org.Objects["PartnerRole"].Records {
		name, _ := setup.GetField("ApiName")
		if !setup.System.IsDeleted && name.String == role.String {
			reverse, _ := setup.GetField("ReverseRole")
			return reverse.String
		}
	}
	return ""
}

func (e *Engine) validateAccountPartner(record storage.Record) error {
	opportunity := fieldServiceReference(record, "OpportunityId")
	from, to := fieldServiceReference(record, "AccountFromId"), fieldServiceReference(record, "AccountToId")
	source := "AccountFromId"
	switch {
	case opportunity == "" && from == "":
		return e.labelledIntegrityError(record.Object, "Either opportunityID or accountFromID required", "OpportunityId", "AccountFromId")
	case opportunity != "" && from != "":
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"OpportunityId", "AccountFromId"}, "Cannot specify both Opportunity and AccountFrom")
	case opportunity != "":
		source = "OpportunityId"
		parent, _ := e.liveReference(record, "OpportunityId", "Opportunity")
		from = fieldServiceReference(parent, "AccountId")
	}
	if to != "" && storage.IDsEqual(from, to) {
		return e.labelledIntegrityError(record.Object, "You can't relate an account to itself.", "AccountToId", source)
	}
	return nil
}

// validateRelatedRecordsBeforeRequired runs after the picklist and length
// checks and before the missing-field checks.
func (e *Engine) validateRelatedRecordsBeforeRequired(record storage.Record) error {
	switch materializedDMLObject(record.Object) {
	case orderObject:
		return e.validateOrderContractAccount(record)
	case userRoleObject:
		return e.validateForecastUser(record, true)
	case recommendationObject:
		return e.validateRecommendationAction(record)
	case accountPartnerObject:
		return e.validateAccountPartner(record)
	case workOrderObject, appointmentObject, workOrderLineObject:
		// A line without its work order fails on that reference first.
		line := materializedDMLObject(record.Object) == workOrderLineObject
		if line {
			if _, found := e.liveReference(record, "WorkOrderId", "WorkOrder"); !found {
				return nil
			}
		}
		if err := e.validateServiceTerritoryActive(record, nil); err != nil {
			return err
		}
		if line {
			return e.validateWorkOrderLineParent(record)
		}
	}
	return nil
}

func (e *Engine) validateRelatedRecordsUpdate(record, existing, final storage.Record) error {
	supplied := func(field string) bool {
		_, set := record.GetField(field)
		return set
	}
	switch materializedDMLObject(record.Object) {
	case orderObject:
		return e.validateOrderContractAccount(final)
	case userRoleObject:
		if supplied("ForecastUserId") {
			return e.validateForecastUser(final, false)
		}
	case recommendationObject:
		if supplied("ActionReference") || record.HasExplicitNull("ActionReference") {
			return e.validateRecommendationAction(final)
		}
	case workOrderObject, appointmentObject, workOrderLineObject:
		if err := e.validateServiceTerritoryActive(final, &existing); err != nil {
			return err
		}
		if materializedDMLObject(record.Object) == workOrderLineObject && supplied("ParentWorkOrderLineItemId") {
			return e.validateWorkOrderLineParent(final)
		}
	}
	return nil
}
