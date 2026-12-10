package dml

import (
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Work order lines derive Product2Id from their price book entry. A direct
// change rejects every work order line in the same DML batch.
func validateWorkOrderLineProductWrite(input storage.Record, previous *storage.Record, batchConflict bool) error {
	if input.Object == "WorkOrderLineItem" && (batchConflict || changesWorkOrderLineProduct(input, previous)) {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"Product2Id"}, "The product cannot be set or updated.")
	}
	return nil
}

func changesWorkOrderLineProduct(input storage.Record, previous *storage.Record) bool {
	product, supplied := input.GetField("Product2Id")
	if previous == nil {
		return supplied && product.Kind != storage.ValueNull
	}
	if !supplied && !input.HasExplicitNull("Product2Id") {
		return false
	}
	return !storage.IDsEqual(fieldServiceReference(*previous, "Product2Id"), idFromStorageValue(product))
}

type fieldServiceRule struct {
	code, message string
	fields        []string
	rejects       func(*Engine, storage.Record) bool
}

// materializedDMLObject identifies DML dispatch keys and lookups of already
// materialized records. These keys do not require eager schema installation.
type materializedDMLObject string

const (
	appointmentTopicTimeSlotObject materializedDMLObject = "AppointmentTopicTimeSlot"
	assignedResourceObject         materializedDMLObject = "AssignedResource"
	productWarrantyTermObject      materializedDMLObject = "ProductWarrantyTerm"
	serviceResourceObject          materializedDMLObject = "ServiceResource"
	serviceCrewMemberObject        materializedDMLObject = "ServiceCrewMember"
	contractLineOutcomeObject      materializedDMLObject = "ContractLineOutcome"
)

// These requirements come from DML observations. They can differ from the
// field traits used by describe.
var fieldServiceRequiredFields = map[materializedDMLObject]string{
	assignedResourceObject: "ServiceAppointmentId",
	"WorkPlan":             "ParentRecordId",
	"ServiceAppointment":   "ParentRecordId",
	"ServiceResource":      "RelatedRecordId",
}

const serviceAppointmentBundleRequiredMessage = "A bundle member service appointment must include a reference to a bundle."

var fieldServiceRules = map[materializedDMLObject][]fieldServiceRule{
	"MaintenanceWorkRule": {
		{"INVALID_FIELD", "Define a recurrence pattern.", []string{"RecurrencePattern"}, calendarMaintenanceRuleNeedsRecurrence},
		{"INVALID_FIELD", "Select a recordset filter criteria.", []string{"RecordsetFilterCriteriaId"}, criteriaMaintenanceRuleNeedsFilter},
	},
	"ReturnOrderLineItem": {
		{"FIELD_INTEGRITY_EXCEPTION", "Enter a number greater than zero.", []string{"QuantityReturned"}, returnQuantityIsNonpositive},
	},
	appointmentTopicTimeSlotObject: {
		{"INVALID_FIELD_FOR_INSERT_UPDATE", "Invalid fields for insert or update, select Time Slot and Work Type Group only.", nil, appointmentTopicHasInvalidType},
	},
	"ProductConsumed": {
		{"FIELD_INTEGRITY_EXCEPTION", "One of Product Item and Price Book Entry must be selected.", []string{"Product2Id"}, productConsumedHasNoItemOrEntry},
	},
	"Shift": {
		{"FIELD_INTEGRITY_EXCEPTION", "The End Time must be later than the Start Time.", []string{"EndTime"}, shiftEndDoesNotFollowStart},
	},
	"TimeSheet": {
		{"INVALID_INPUT", "Complete this field.", []string{"ServiceResourceId"}, timeSheetHasNoResource},
	},
	"TimeSlot": {
		{"FIELD_INTEGRITY_EXCEPTION", "The Start Time must be earlier than the End Time.", []string{"StartTime"}, timeSlotEndDoesNotFollowStart},
	},
	"ServiceResource": {
		{"INVALID_FIELD", "The Location must be an inventory and mobile location.", []string{"LocationId"}, serviceResourceLocationIsNotMobileInventory},
	},
	"ServiceAppointment": {
		{"INVALID_FIELD", serviceAppointmentBundleRequiredMessage, []string{"IsBundle"}, serviceAppointmentRelatedRecordIsNotBundle},
	},
}

var contractOutcomeFilterRequired = fieldServiceRule{
	"FIELD_INTEGRITY_EXCEPTION", "The Recordset Filter Criteria field is required.",
	[]string{"RecordsetFilterCriteriaId"}, contractOutcomeHasNoFilter,
}

var fieldServiceInsertRules = map[materializedDMLObject][]fieldServiceRule{
	"Shift": {
		{"FIELD_INTEGRITY_EXCEPTION", "The filter criteria isn't available for Shifts. Enter a different filter criteria, or remove it.", []string{"RecordsetFilterCriteriaId"}, shiftHasUnavailableFilter},
	},
	"ServiceAppointment": {
		{"INVALID_FIELD", serviceAppointmentBundleRequiredMessage, []string{"IsBundle"}, serviceAppointmentHasBundleWithoutMembership},
	},
	"MaintenanceWorkRule": {
		{"INVALID_FIELD", "Both maintenance plan and maintenance asset foreign keys present: Select only a maintenance plan or maintenance asset.", []string{"ParentMaintenanceRecordId", "ParentMaintenancePlanId"}, maintenanceRuleHasBothParents},
		{"MISSING_ARGUMENT", "Neither maintenance plan nor maintenance asset foreign keys present: Select either a maintenance plan or maintenance asset.", []string{"ParentMaintenanceRecordId", "ParentMaintenancePlanId"}, maintenanceRuleHasNeitherParent},
		{"INVALID_FIELD", "You can’t use recordset filter criteria for a calendar based work rule. To continue, remove the recordset filter criteria.", []string{"RecurrencePattern", "RecordsetFilterCriteriaId"}, calendarMaintenanceRuleHasFilter},
		{"INVALID_FIELD", "Associate a recordset filter criteria with a maintenance asset, not a maintenance plan.", []string{"ParentMaintenancePlanId"}, criteriaMaintenanceRuleHasPlanFilter},
	},
	"ServiceResource": {
		{"FIELD_INTEGRITY_EXCEPTION", "Invalid Resource Type. Service Resources that are Service Crews must use the Crew resource type.", []string{"ResourceType"}, technicianHasCrew},
		{"INVALID_FIELD", "The Service Resource can't be activated because its related Service Crew has no active Service Crew Members.", []string{"IsActive"}, activeCrewResourceHasNoActiveMembers},
	},
	"WorkOrder": {
		{"FIELD_INTEGRITY_EXCEPTION", "You must set both maintenance plan and the suggested maintenance date before saving a work order.", []string{"SuggestedMaintenanceDate"}, missingSuggestedMaintenanceDate},
	},
	"WorkOrderLineItem": {
		{"FIELD_INTEGRITY_EXCEPTION", "You must set both maintenance plan and the suggested maintenance date before saving a work order line item.", []string{"SuggestedMaintenanceDate"}, missingSuggestedMaintenanceDate},
	},
	"ContractLineOutcome": {
		contractOutcomeFilterRequired,
	},
	// Native accepts a line item added to an existing plan (R5G3-12), so
	// this applies to inserts only.
	"WorkPlan": {
		{"FIELD_INTEGRITY_EXCEPTION", "Leave the Work Order Line Item field blank", []string{"WorkOrderLineItemId"}, workPlanLineItemWithWorkOrderParent},
	},
	productWarrantyTermObject: {
		{"UNKNOWN_EXCEPTION", "Select either Covered Product or Covered Product Family.", []string{"CoveredProductId"}, warrantyTermHasNoCoverage},
	},
	"SerializedProduct": {
		{"FIELD_INTEGRITY_EXCEPTION", "That product isn't serialized.", []string{"Product2Id"}, serializedProductUsesUnserializedProduct},
		{"FIELD_INTEGRITY_EXCEPTION", "That product isn’t associated with that product item.", []string{"Product2Id"}, serializedProductDoesNotMatchItem},
	},
}

func (e *Engine) validateFieldServiceRecord(record storage.Record, inserting bool) error {
	if inserting {
		if materializedDMLObject(record.Object) == contractLineOutcomeObject && contractOutcomeHasNoFilter(e, record) {
			if err := e.validateContractOutcomeParent(record); err != nil {
				return err
			}
		}
		if err := e.validateFieldServiceRules(record, fieldServiceInsertRules[materializedDMLObject(record.Object)]); err != nil {
			return err
		}
	}
	return e.validateFieldServiceRules(record, fieldServiceRules[materializedDMLObject(record.Object)])
}

// Execute Anonymous appends the field label to these captured messages
// (nulls_order_workparent_lookup/tier2/workplan-line-item/org.tsv).
var anonymousFieldServiceSuffix = map[string]string{
	"Leave the Work Order Line Item field blank": ": Work Order Line Item ID",
}

func (e *Engine) validateFieldServiceRules(record storage.Record, rules []fieldServiceRule) error {
	for _, rule := range rules {
		if rule.rejects(e, record) {
			message := rule.message
			if e.ToolingExecuteAnonymous {
				message += anonymousFieldServiceSuffix[rule.message]
			}
			return dmlErrorf(rule.code, rule.fields, "%s", message)
		}
	}
	return nil
}

func fieldServiceReference(record storage.Record, field string) storage.ID {
	value, _ := record.GetField(field)
	return idFromStorageValue(value)
}

func missingSuggestedMaintenanceDate(e *Engine, record storage.Record) bool {
	if fieldServiceReference(record, "MaintenancePlanId") == "" {
		return false
	}
	if _, available := e.Org.Objects[record.Object].Definition.Fields["SuggestedMaintenanceDate"]; !available {
		return false
	}
	date, present := record.GetField("SuggestedMaintenanceDate")
	return !present || date.Kind == storage.ValueNull
}

func workPlanLineItemWithWorkOrderParent(e *Engine, record storage.Record) bool {
	if fieldServiceReference(record, "WorkOrderLineItemId") == "" {
		return false
	}
	parentID := fieldServiceReference(record, "ParentRecordId")
	_, _, found := storage.LookupRecordByID(e.Org.Objects["WorkOrder"].Records, parentID)
	return found
}

func serviceAppointmentHasBundleWithoutMembership(e *Engine, record storage.Record) bool {
	bundleID := fieldServiceReference(record, "RelatedBundleId")
	isMember, _ := record.GetField("IsBundleMember")
	if bundleID == "" || isMember.Boolean {
		return false
	}
	_, _, found := storage.LookupRecordByID(e.Org.Objects["ServiceAppointment"].Records, bundleID)
	return found
}

func serviceAppointmentRelatedRecordIsNotBundle(e *Engine, record storage.Record) bool {
	bundleID := fieldServiceReference(record, "RelatedBundleId")
	_, bundle, found := storage.LookupRecordByID(e.Org.Objects["ServiceAppointment"].Records, bundleID)
	isBundle, _ := bundle.GetField("IsBundle")
	return found && !isBundle.Boolean
}

func technicianHasCrew(_ *Engine, record storage.Record) bool {
	resourceType, _ := record.GetField("ResourceType")
	return resourceType.String == "T" && fieldServiceReference(record, "ServiceCrewId") != ""
}

func activeCrewResourceHasNoActiveMembers(e *Engine, record storage.Record) bool {
	resourceType, _ := record.GetField("ResourceType")
	isActive, _ := record.GetField("IsActive")
	crewID := fieldServiceReference(record, "ServiceCrewId")
	if resourceType.String != "C" || !isActive.Boolean || crewID == "" {
		return false
	}
	resources := e.Org.Objects[string(serviceResourceObject)].Records
	// Activation checks the member resource's IsActive, regardless of membership dates.
	for _, member := range e.Org.Objects[string(serviceCrewMemberObject)].Records {
		if member.System.IsDeleted || !storage.IDsEqual(crewID, fieldServiceReference(member, "ServiceCrewId")) {
			continue
		}
		_, resource, found := storage.LookupRecordByID(resources, fieldServiceReference(member, "ServiceResourceId"))
		active, _ := resource.GetField("IsActive")
		if found && !resource.System.IsDeleted && active.Boolean {
			return false
		}
	}
	return true
}

func serviceResourceLocationIsNotMobileInventory(e *Engine, record storage.Record) bool {
	locationID := fieldServiceReference(record, "LocationId")
	_, location, found := storage.LookupRecordByID(e.Org.Objects["Location"].Records, locationID)
	inventory, _ := location.GetField("IsInventoryLocation")
	mobile, _ := location.GetField("IsMobile")
	return found && (!inventory.Boolean || !mobile.Boolean)
}

func shiftHasUnavailableFilter(e *Engine, record storage.Record) bool {
	if !e.Options.IsolatedApexTest || !e.Org.MessagingLookupShape() || !(apexversion.Range{Since: 52, Until: 69}).Allows(e.Options.ApexSourceAPIVersion) {
		return false
	}
	field := e.Org.Objects[record.Object].Definition.Fields["RecordsetFilterCriteriaId"]
	filter, _, found := formulaParentRecord(*e.Org, field, fieldServiceReference(record, "RecordsetFilterCriteriaId"))
	source, _ := filter.GetField("SourceObject")
	active, _ := filter.GetField("IsActive")
	return found && !active.Boolean && !strings.EqualFold(source.String, record.Object)
}

func shiftEndDoesNotFollowStart(_ *Engine, record storage.Record) bool {
	start, _ := record.GetField("StartTime")
	end, _ := record.GetField("EndTime")
	startTime, startOK := parseFormulaDateTime(start.String)
	endTime, endOK := parseFormulaDateTime(end.String)
	return startOK && endOK && !startTime.Before(endTime)
}

func timeSlotEndDoesNotFollowStart(_ *Engine, record storage.Record) bool {
	start, _ := record.GetField("StartTime")
	end, _ := record.GetField("EndTime")
	startTime, startErr := time.Parse("15:04:05", strings.TrimSuffix(start.String, "Z"))
	endTime, endErr := time.Parse("15:04:05", strings.TrimSuffix(end.String, "Z"))
	return startErr == nil && endErr == nil && !startTime.Before(endTime)
}

func timeSheetHasNoResource(_ *Engine, record storage.Record) bool {
	return fieldServiceReference(record, "ServiceResourceId") == ""
}

func productConsumedHasNoItemOrEntry(_ *Engine, record storage.Record) bool {
	return fieldServiceReference(record, "ProductItemId") == "" && fieldServiceReference(record, "PricebookEntryId") == ""
}

func (e *Engine) workOrdersMissingPricebook(records []storage.Record) map[storage.ID]struct{} {
	var missing map[storage.ID]struct{}
	for _, record := range records {
		if !strings.EqualFold(record.Object, "WorkOrderLineItem") {
			continue
		}
		if orderID, conflict := e.workOrderLinePricebookConflict(record); orderID != "" || conflict {
			if missing == nil {
				missing = make(map[storage.ID]struct{})
			}
			// The empty key records that some line in the statement has an
			// incompatible entry; unpriced orders are keyed by their ID.
			missing[orderID] = struct{}{}
		}
	}
	return missing
}

// The returned ID identifies a live parent that has no pricebook. A different
// reason for the conflict has no effect on the other lines in the statement.
func (e *Engine) workOrderLinePricebookConflict(record storage.Record) (storage.ID, bool) {
	entryID := fieldServiceReference(record, "PricebookEntryId")
	_, entry, hasEntry := storage.LookupRecordByID(e.Org.Objects["PricebookEntry"].Records, entryID)
	if !hasEntry || entry.System.IsDeleted {
		return "", false
	}
	orderID := fieldServiceReference(record, "WorkOrderId")
	orderID, order, hasOrder := storage.LookupRecordByID(e.Org.Objects["WorkOrder"].Records, orderID)
	if !hasOrder || order.System.IsDeleted {
		return "", false
	}
	orderBook := fieldServiceReference(order, "Pricebook2Id")
	if orderBook == "" {
		return orderID, true
	}
	entryBook := fieldServiceReference(entry, "Pricebook2Id")
	return "", entryBook != "" && !storage.IDsEqual(orderBook, entryBook)
}

func (e *Engine) validateWorkOrderLinePricebook(record storage.Record, workOrdersMissingPricebook map[storage.ID]struct{}, foreignPricebookInBatch bool) error {
	if record.Object != "WorkOrderLineItem" {
		return nil
	}
	_, incompatible := e.workOrderLinePricebookConflict(record)
	// A foreign-pricebook entry in the batch fails every entry-less line,
	// including explicit nulls, across parent orders (R5G3-1).
	if !incompatible && foreignPricebookInBatch && fieldServiceReference(record, "PricebookEntryId") == "" {
		incompatible = true
	}
	// The map holds unpriced work order IDs, and the empty key marks an entry
	// from a different pricebook than its priced order. A line that leaves the
	// entry out shares the native error with any conflict in the statement.
	// An explicit null does too when the conflict is a priced-order mismatch
	// (R5G3-1, R5G3-3), but with an unpriced conflict only on the same order.
	if !incompatible && len(workOrdersMissingPricebook) != 0 {
		if fieldServiceReference(record, "PricebookEntryId") == "" {
			if !record.HasExplicitNull("PricebookEntryId") {
				incompatible = true
			} else if _, mismatch := workOrdersMissingPricebook[""]; mismatch {
				incompatible = true
			} else {
				orderID := fieldServiceReference(record, "WorkOrderId")
				orderID, _, _ = storage.LookupRecordByID(e.Org.Objects["WorkOrder"].Records, orderID)
				_, incompatible = workOrdersMissingPricebook[orderID]
			}
		}
	}
	if !incompatible {
		return nil
	}
	const code = "FIELD_INTEGRITY_EXCEPTION"
	const message = WorkOrderLinePricebookError
	// Native insert reports the same error twice in Database.SaveResult.
	return dmlError{code: code, message: message, fields: []string{"PricebookEntryId"},
		workOrderLinePricebookInsert: true,
		additionalErrors:             []Error{{StatusCode: code, Message: message, Fields: []string{"PricebookEntryId"}}}}
}

func (e *Engine) applyWorkOrderLineProduct(record *storage.Record, previous *storage.Record) {
	if record.Object != "WorkOrderLineItem" {
		return
	}
	entryID := fieldServiceReference(*record, "PricebookEntryId")
	if previous == nil && entryID == "" ||
		previous != nil && storage.IDsEqual(entryID, fieldServiceReference(*previous, "PricebookEntryId")) {
		return
	}
	definition := e.Org.Objects["WorkOrderLineItem"].Definition
	deleteCaseInsensitiveFieldAlias(definition, e.Org.Namespace, record.Fields, "Product2Id")
	delete(record.Fields, "Product2Id")
	deleteExplicitNull(record.ExplicitNulls, "Product2Id")
	if product, found := e.pricebookEntryProduct(entryID); found && product.Kind != storage.ValueNull {
		record.Fields["Product2Id"] = product.Clone()
	}
}

func appointmentTopicHasInvalidType(_ *Engine, record storage.Record) bool {
	return fieldServiceReference(record, "WorkTypeId") != "" || fieldServiceReference(record, "WorkTypeGroupId") == ""
}

func returnQuantityIsNonpositive(_ *Engine, record storage.Record) bool {
	value, present := record.GetField("QuantityReturned")
	if !present || value.Kind == storage.ValueNull {
		return true
	}
	quantity, numeric := assignmentNumber(value)
	return numeric && quantity <= 0
}

func maintenanceRuleHasBothParents(_ *Engine, record storage.Record) bool {
	return fieldServiceReference(record, "ParentMaintenancePlanId") != "" &&
		fieldServiceReference(record, "ParentMaintenanceRecordId") != ""
}

func maintenanceRuleHasNeitherParent(_ *Engine, record storage.Record) bool {
	return fieldServiceReference(record, "ParentMaintenancePlanId") == "" &&
		fieldServiceReference(record, "ParentMaintenanceRecordId") == ""
}

const calendarMaintenanceRuleType = "Calendar" // Picklist API value.

func calendarMaintenanceRuleHasFilter(_ *Engine, record storage.Record) bool {
	ruleType, _ := record.GetField("Type")
	return strings.EqualFold(ruleType.String, calendarMaintenanceRuleType) &&
		fieldServiceReference(record, "RecordsetFilterCriteriaId") != ""
}

func calendarMaintenanceRuleNeedsRecurrence(_ *Engine, record storage.Record) bool {
	ruleType, _ := record.GetField("Type")
	if ruleType.String != "" && !strings.EqualFold(ruleType.String, calendarMaintenanceRuleType) {
		return false
	}
	hasPlan := fieldServiceReference(record, "ParentMaintenancePlanId") != ""
	hasAsset := fieldServiceReference(record, "ParentMaintenanceRecordId") != ""
	pattern, _ := record.GetField("RecurrencePattern")
	return hasPlan != hasAsset && strings.TrimSpace(pattern.String) == ""
}

func criteriaMaintenanceRuleHasPlanFilter(_ *Engine, record storage.Record) bool {
	ruleType, _ := record.GetField("Type")
	return strings.EqualFold(ruleType.String, "CriteriaValue") &&
		fieldServiceReference(record, "ParentMaintenancePlanId") != "" &&
		fieldServiceReference(record, "RecordsetFilterCriteriaId") != ""
}

func criteriaMaintenanceRuleNeedsFilter(_ *Engine, record storage.Record) bool {
	ruleType, _ := record.GetField("Type")
	return strings.EqualFold(ruleType.String, "CriteriaValue") &&
		fieldServiceReference(record, "ParentMaintenanceRecordId") != "" &&
		fieldServiceReference(record, "ParentMaintenancePlanId") == "" &&
		fieldServiceReference(record, "RecordsetFilterCriteriaId") == ""
}

func missingWarrantyCoverageErrors() error {
	const message = "Select either Covered Product or Covered Product Family."
	return dmlErrors(
		fieldServiceError("UNKNOWN_EXCEPTION", "CoveredProductId", message),
		fieldServiceError("UNKNOWN_EXCEPTION", "CoveredProductFamily", message),
	)
}

func warrantyTermHasNoCoverage(_ *Engine, record storage.Record) bool {
	family, _ := record.GetField("CoveredProductFamily")
	return fieldServiceReference(record, "CoveredProductId") == "" && strings.TrimSpace(family.String) == ""
}

func serializedProductUsesUnserializedProduct(e *Engine, record storage.Record) bool {
	productID := fieldServiceReference(record, "Product2Id")
	_, product, found := storage.LookupRecordByID(e.Org.Objects["Product2"].Records, productID)
	serialFlag, _ := product.GetField("IsSerialized")
	return found && !serialFlag.Boolean
}

func serializedProductDoesNotMatchItem(e *Engine, record storage.Record) bool {
	field := e.Org.Objects[record.Object].Definition.Fields["ProductItemId"]
	item, _, found := formulaParentRecord(*e.Org, field, fieldServiceReference(record, "ProductItemId"))
	return found && !storage.IDsEqual(fieldServiceReference(record, "Product2Id"), fieldServiceReference(item, "Product2Id"))
}

func (e *Engine) validateContractOutcomeParent(record storage.Record) error {
	field := e.Org.Objects[record.Object].Definition.Fields["ContractLineItemId"]
	line, _, found := formulaParentRecord(*e.Org, field, fieldServiceReference(record, "ContractLineItemId"))
	if !found || fieldServiceReference(line, "AssetId") != "" {
		return nil
	}
	failure := dmlError{
		code:    "INVALID_INPUT",
		message: contractLineMissingAssetMessage(line),
		fields:  []string{"ContractLineItemId"},
	}
	if contractOutcomeHasNoFilter(e, record) {
		rule := contractOutcomeFilterRequired
		failure.additionalErrors = []Error{{StatusCode: rule.code, Message: rule.message, Fields: rule.fields}}
	}
	return failure
}

func contractOutcomeHasNoFilter(e *Engine, record storage.Record) bool {
	definition := e.Org.Objects[record.Object].Definition
	_, available := storage.ResolveFieldName(definition, e.Org.Namespace, "RecordsetFilterCriteriaId")
	return available && fieldServiceReference(record, "RecordsetFilterCriteriaId") == ""
}

// These insert errors were captured at the intermediate API versions and 68.0.
// The endpoint captures at 62.0 and 67.0 reported different errors.
func (e *Engine) validateVersionedFieldServiceInsert(record storage.Record) error {
	object := materializedDMLObject(record.Object)
	// The saved crew lookup inserts check the resource before requiring an appointment.
	if object == assignedResourceObject && record.HasExplicitNull("ServiceCrewId") && insertFieldOmitted(record, "ServiceAppointmentId") &&
		e.SavedApexTest && e.Options.IsolatedApexTest && !e.Options.ApexUserMode && e.Org.MessagingLookupShape() &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(e.Options.ApexSourceAPIVersion) {
		id := fieldServiceReference(record, "ServiceResourceId")
		if _, resource, found := storage.LookupRecordByID(e.Org.Objects[string(serviceResourceObject)].Records, id); found {
			active, _ := resource.GetField("IsActive")
			if !active.Boolean {
				return dmlErrorf("INVALID_FIELD", []string{"ServiceResourceId"}, "This Service Resource is inactive. You can only assign Service Appointment to active Service Resources.")
			}
			return nil
		}
	}
	switch object {
	case assignedResourceObject, serviceResourceObject, productWarrantyTermObject:
	default:
		return nil
	}
	switch e.Options.ApexSourceAPIVersion {
	case "63.0", "64.0", "65.0", "66.0", "68.0":
	default:
		return nil
	}

	switch object {
	case assignedResourceObject:
		_, supplied := record.GetField("ServiceAppointmentId")
		if !supplied && !record.HasExplicitNull("ServiceAppointmentId") && fieldServiceReference(record, "ServiceResourceId") != "" {
			return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil, "insufficient access rights on cross-reference id")
		}
	case serviceResourceObject:
		resourceType, _ := record.GetField("ResourceType")
		if resourceType.String == "T" && record.HasExplicitNull("RelatedRecordId") && fieldServiceReference(record, "ServiceCrewId") == "" {
			return dmlErrors(
				fieldServiceError("REQUIRED_FIELD_MISSING", "RelatedRecordId", "Required fields are missing: [RelatedRecordId]"),
				fieldServiceError("REQUIRED_FIELD_MISSING", "ServiceCrewId", "Required fields are missing: [ServiceCrewId]"),
			)
		}
	case productWarrantyTermObject:
		family, _ := record.GetField("CoveredProductFamily")
		if fieldServiceReference(record, "WarrantyTermId") != "" && fieldServiceReference(record, "CoveredProductId") == "" && strings.TrimSpace(family.String) == "" {
			return missingWarrantyCoverageErrors()
		}
	}
	return nil
}

func (e *Engine) validateAppointmentBundleUpdate(record storage.Record) error {
	if record.Object != "ServiceAppointment" {
		return nil
	}
	bundleID := fieldServiceReference(record, "RelatedBundleId")
	_, bundle, found := storage.LookupRecordByID(e.Org.Objects["ServiceAppointment"].Records, bundleID)
	isBundle, _ := bundle.GetField("IsBundle")
	if !found || isBundle.Boolean {
		return nil
	}
	isMember, _ := record.GetField("IsBundleMember")
	if isMember.Boolean {
		return dmlErrorf("INVALID_FIELD", []string{"RelatedBundleId"},
			"Reference a service appointment that’s a bundle service appointment.")
	}
	return dmlErrorf("INVALID_FIELD", []string{"IsBundle"}, serviceAppointmentBundleRequiredMessage)
}

func (e *Engine) validateServiceResourceInsert(record storage.Record) error {
	if record.Object != "ServiceResource" {
		return nil
	}
	resourceType, _ := record.GetField("ResourceType")
	isActive, _ := record.GetField("IsActive")
	crewID := fieldServiceReference(record, "ServiceCrewId")
	if resourceType.String == "C" && isActive.Boolean && crewID != "" && !e.crewHasActiveMember(crewID) {
		return dmlErrorf("INVALID_FIELD", []string{"IsActive"},
			"The Service Resource can't be activated because its related Service Crew has no active Service Crew Members.")
	}
	userID := fieldServiceReference(record, "RelatedRecordId")
	if (resourceType.String == "" || resourceType.String == "T") && userID != "" && e.Org.HasCapturedB2BCommerceShape() {
		_, user, _ := storage.LookupRecordByID(e.Org.Objects["User"].Records, userID)
		_, profile, _ := storage.LookupRecordByID(e.Org.Objects["Profile"].Records, fieldServiceReference(user, "ProfileId"))
		if storage.ProfileName(profile) == "Minimum Access - Salesforce" {
			return dmlErrorf("INVALID_FIELD", []string{"RelatedRecordId"}, "Looks like the selected user doesn't have permission to be a service resource. Your Salesforce admin can help with that.")
		}
	}
	if resourceType.String == "D" && userID != "" && !e.userHasFieldServiceDispatcherPermission(userID) {
		return dmlErrorf("INVALID_FIELD", []string{"RelatedRecordId"},
			`Only users with the "Field Service Dispatcher" user permission can be dispatchers. Contact your Salesforce admin for help.`)
	}
	return nil
}

func fieldServiceError(code, field, message string) Error {
	return Error{StatusCode: code, Fields: []string{field}, Message: message}
}

// dmlErrors reports several native errors for one row, first error leading.
func dmlErrors(first Error, rest ...Error) error {
	return dmlError{code: first.StatusCode, message: first.Message, fields: first.Fields, additionalErrors: rest}
}

// An entry change on an existing line must belong to the order's pricebook.
// Clearing the entry also clears the derived product, which native rejects
// while a quantity or unit price is supplied.
func (e *Engine) validateWorkOrderLineEntryUpdate(record, previous storage.Record) error {
	if record.Object != "WorkOrderLineItem" {
		return nil
	}
	entryID := fieldServiceReference(record, "PricebookEntryId")
	if storage.IDsEqual(entryID, fieldServiceReference(previous, "PricebookEntryId")) {
		return nil
	}
	if entryID != "" {
		if _, incompatible := e.workOrderLinePricebookConflict(record); incompatible {
			return workOrderLinePricebookError()
		}
		return nil
	}
	var failures []Error
	for _, amount := range []struct{ field, label string }{{"Quantity", "Quantity"}, {"UnitPrice", "Unit Price"}} {
		value, supplied := record.GetField(amount.field)
		if supplied && value.Kind != storage.ValueNull {
			failures = append(failures, fieldServiceError("FIELD_INTEGRITY_EXCEPTION", amount.field,
				"You can only add a "+amount.label+" if the work order line item has a product assigned to it."))
		}
	}
	if len(failures) > 0 {
		return dmlErrors(failures[0], failures[1:]...)
	}
	return nil
}

func workOrderLinePricebookError() error {
	const code = "FIELD_INTEGRITY_EXCEPTION"
	first := fieldServiceError(code, "PricebookEntryId", WorkOrderLinePricebookError)
	return dmlErrors(first, first)
}

const WorkOrderLinePricebookError = "The pricebook entry you selected belongs to a different pricebook than the one specified on the parent work order, or the parent work order doesn’t list a pricebook. Correct the issue and try again."

// A foreign-pricebook entry in an insert also fails entryless lines in the
// same statement, across parent orders. Rows rejected by length or lookup
// checks do not cause it.
func (e *Engine) hasForeignPricebookWorkOrderLine(records []storage.Record) bool {
	for _, record := range records {
		if !strings.EqualFold(record.Object, "WorkOrderLineItem") {
			continue
		}
		if orderID, incompatible := e.workOrderLinePricebookConflict(record); !incompatible || orderID != "" {
			continue
		}
		object, _, err := e.object(record.Object)
		if err != nil {
			continue
		}
		candidate := record.Clone()
		if e.applyStringLengthRules(object.Definition, &candidate, e.Options.UTF16ExternalIDInsert, true) == nil &&
			e.validateInsertReferences(object.Definition, candidate, true) == nil {
			return true
		}
	}
	return false
}

func (e *Engine) crewHasActiveMember(crewID storage.ID) bool {
	resources := e.Org.Objects["ServiceResource"].Records
	for _, member := range e.Org.Objects["ServiceCrewMember"].Records {
		if member.System.IsDeleted || !storage.IDsEqual(crewID, fieldServiceReference(member, "ServiceCrewId")) {
			continue
		}
		_, resource, found := storage.LookupRecordByID(resources, fieldServiceReference(member, "ServiceResourceId"))
		active, _ := resource.GetField("IsActive")
		if found && !resource.System.IsDeleted && active.Boolean {
			return true
		}
	}
	return false
}

// Apex API versions whose Field Service insert behavior was captured
// separately from 62.0 and 67.0 (R5G3-24).
func (e *Engine) capturedIntermediateFieldServiceAPI() bool {
	switch e.Options.ApexSourceAPIVersion {
	case "63.0", "64.0", "65.0", "66.0", "68.0":
		return true
	}
	return false
}

// Compare updates against the pre-statement records before any line is written.
func (e *Engine) workOrderLineProductBatchConflict(records []storage.Record, updating bool) bool {
	if len(records) < 2 {
		return false
	}
	for _, record := range records {
		if !strings.EqualFold(record.Object, "WorkOrderLineItem") {
			continue
		}
		var previous *storage.Record
		if updating {
			_, stored, found := storage.LookupRecordByID(e.Org.Objects["WorkOrderLineItem"].Records, record.ID)
			if !found || stored.System.IsDeleted {
				continue
			}
			previous = &stored
		}
		if changesWorkOrderLineProduct(record, previous) {
			return true
		}
	}
	return false
}

func (e *Engine) userHasFieldServiceDispatcherPermission(userID storage.ID) bool {
	const permission = "PermissionsFieldServiceDispatcher"
	_, user, found := storage.LookupRecordByID(e.Org.Objects["User"].Records, userID)
	if !found || user.System.IsDeleted {
		return false
	}
	_, profile, _ := storage.LookupRecordByID(e.Org.Objects["Profile"].Records, fieldServiceReference(user, "ProfileId"))
	if enabled, _ := profile.GetField(permission); enabled.Boolean {
		return true
	}
	sets := e.Org.Objects["PermissionSet"].Records
	for _, assignment := range e.Org.Objects["PermissionSetAssignment"].Records {
		if assignment.System.IsDeleted || !storage.IDsEqual(userID, fieldServiceReference(assignment, "AssigneeId")) {
			continue
		}
		if active, known := PermissionAssignmentState(assignment, e.Now); known && !active {
			continue
		}
		_, set, exists := storage.LookupRecordByID(sets, fieldServiceReference(assignment, "PermissionSetId"))
		if enabled, _ := set.GetField(permission); exists && !set.System.IsDeleted && enabled.Boolean {
			return true
		}
	}
	return false
}

// A work plan without a parent record takes its line item, else its work
// order, as the parent at these versions.
func (e *Engine) inferWorkPlanParent(record *storage.Record) {
	if record.Object != "WorkPlan" || !e.capturedIntermediateFieldServiceAPI() {
		return
	}
	if _, supplied := record.GetField("ParentRecordId"); supplied || record.HasExplicitNull("ParentRecordId") {
		return
	}
	for _, field := range []string{"WorkOrderLineItemId", "WorkOrderId"} {
		if id := fieldServiceReference(*record, field); id != "" {
			record.Fields["ParentRecordId"] = storage.IDValue(id)
			return
		}
	}
}

func validateServiceResourceReferenceUpdate(input, merged storage.Record) error {
	if input.Object != "ServiceResource" || !input.HasExplicitNull("RelatedRecordId") ||
		fieldServiceReference(merged, "ServiceCrewId") != "" {
		return nil
	}
	return dmlError{
		code:    "REQUIRED_FIELD_MISSING",
		message: "Required fields are missing: [RelatedRecordId]",
		fields:  []string{"RelatedRecordId"},
		additionalErrors: []Error{{
			StatusCode: "REQUIRED_FIELD_MISSING",
			Message:    "Required fields are missing: [ServiceCrewId]",
			Fields:     []string{"ServiceCrewId"},
		}},
	}
}

func validateMaintenanceWorkRuleInsert(record storage.Record) error {
	if record.Object != "MaintenanceWorkRule" {
		return nil
	}
	const code = "INVALID_FIELD"
	ruleType, _ := record.GetField("Type")
	hasPlan := fieldServiceReference(record, "ParentMaintenancePlanId") != ""
	hasAsset := fieldServiceReference(record, "ParentMaintenanceRecordId") != ""
	hasFilter := fieldServiceReference(record, "RecordsetFilterCriteriaId") != ""
	switch {
	case strings.EqualFold(ruleType.String, "Calendar") || ruleType.String == "":
		if hasFilter {
			return dmlErrorf(code, []string{"RecurrencePattern", "RecordsetFilterCriteriaId"},
				"You can’t use recordset filter criteria for a calendar based work rule. To continue, remove the recordset filter criteria.")
		}
		if pattern, _ := record.GetField("RecurrencePattern"); hasPlan != hasAsset && strings.TrimSpace(pattern.String) == "" {
			return dmlErrorf(code, []string{"RecurrencePattern"}, "Define a recurrence pattern.")
		}
	case strings.EqualFold(ruleType.String, "CriteriaValue"):
		const planMessage = "Associate a recordset filter criteria with a maintenance asset, not a maintenance plan."
		if !hasFilter && (hasPlan || hasAsset) {
			missingFilter := dmlError{
				code:    code,
				message: "Select a recordset filter criteria.",
				fields:  []string{"RecordsetFilterCriteriaId"},
			}
			if hasPlan {
				missingFilter.additionalErrors = []Error{{
					StatusCode: code,
					Message:    planMessage,
					Fields:     []string{"ParentMaintenancePlanId"},
				}}
			}
			return missingFilter
		}
		if hasPlan {
			return dmlErrorf(code, []string{"ParentMaintenancePlanId"}, planMessage)
		}
	}
	return nil
}
