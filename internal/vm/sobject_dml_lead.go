package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) convertLeadOne(convert Value, result *Result) (Value, error) {
	if vm.Org == nil {
		return Null, fmt.Errorf("DML requires org state")
	}
	if convert.Kind != ValueObject || !strings.EqualFold(convert.Type, "Database.LeadConvert") {
		return Null, fmt.Errorf("Database.convertLead expects Database.LeadConvert")
	}
	if databaseLeadConvertBool(convert, "bypassAccountDedupeCheck") ||
		databaseLeadConvertBool(convert, "bypassContactDedupeCheck") ||
		databaseLeadConvertBool(convert, "sendNotificationEmail") {
		return Null, unsupportedCallError("Database.convertLead dedupe/notification local lead conversion surface")
	}
	if value, ok := databaseLeadConvertField(convert, "relatedPersonAccountId"); ok && value.Kind != ValueNull {
		return Null, unsupportedCallError("Database.convertLead person account local lead conversion surface")
	}
	if value, ok := databaseLeadConvertField(convert, "relatedPersonAccountRecord"); ok && value.Kind != ValueNull {
		return Null, unsupportedCallError("Database.convertLead person account local lead conversion surface")
	}
	leadIDValue, ok := databaseLeadConvertField(convert, "leadId")
	if !ok || !isApexIDLikeValue(leadIDValue) {
		// A missing conversion reference has no field names.
		return databaseLeadConvertErrorResult("", dml.Error{StatusCode: "INVALID_CROSS_REFERENCE_KEY", Message: "LeadConvert.leadId is required"}), nil
	}
	leadID := storage.ID(scalarText(leadIDValue))
	leadState, ok := vm.Org.Objects["Lead"]
	if !ok {
		return Null, fmt.Errorf("Database.convertLead requires Lead metadata")
	}
	storedLeadID, lead, ok := findRecordByLooseID(leadState, leadID)
	if !ok {
		return databaseLeadConvertFailure(string(leadID), "Lead not found"), nil
	}
	leadID = lead.ID
	// Validate against the converted-status metadata
	// queried by callers, before any conversion writes.
	if status, supplied := databaseLeadConvertField(convert, "convertedStatus"); supplied && status.Kind == ValueString && status.Text != "" {
		if statuses, available := vm.Org.Objects["LeadStatus"]; available && len(statuses.Records) > 0 {
			valid := false
			for _, row := range statuses.Records {
				converted, _ := row.GetField("IsConverted")
				label, _ := row.GetField("MasterLabel")
				if converted.Kind == storage.ValueBoolean && converted.Boolean && label.Kind == storage.ValueString && strings.EqualFold(label.String, status.Text) {
					valid = true
					break
				}
			}
			if !valid {
				return databaseLeadConvertErrorResult(string(leadID), dml.Error{StatusCode: "INVALID_STATUS", Fields: []string{"Status"}, Message: "Invalid converted status"}), nil
			}
		}
	}
	if databaseLeadConvertBool(convert, "doNotCreateOpportunity") {
		name, hasName := databaseLeadConvertField(convert, "opportunityName")
		id, hasID := databaseLeadConvertField(convert, "opportunityId")
		if (hasName && name.Kind != ValueNull) || (hasID && id.Kind != ValueNull) {
			message := "One or more leads couldn't be converted. If doNotCreateOpportunity is true, opportunityName and opportunityId must be null."
			err := databaseDMLException("convertLead", []dml.Result{{
				StatusCode: "INVALID_FIELD", Fields: []string{"Id"}, Error: message,
			}}, nil)
			err.(*apexThrowError).value.Fields["message"] = String("ConvertLead failed. First exception on row 0; first error: INVALID_FIELD, " + message + ": [Id]")
			// LeadConvert option errors expose field names but no SObject tokens.
			details := err.(*apexThrowError).value.Fields["__dmlErrors"]
			details.Coll.GetList()[0].Fields["fieldTokens"] = Null
			return Null, err
		}
	}
	// Conversion changes read-only Lead fields internally, but still exposes the
	// update transition to Apex triggers. Preserve the old row before any writes.
	var oldLead storage.Record
	var triggerBackup *storage.OrgState
	if len(vm.triggersForOperation("Lead", triggerTimingAfter, "update")) != 0 {
		oldLead = lead.Clone()
		backup := snapshotRuntimeOrgState(vm.Org)
		triggerBackup = &backup
	}
	accountID, err := vm.convertLeadAccountID(convert, lead, result)
	if err != nil {
		return Null, err
	}
	contactID, err := vm.convertLeadContactID(convert, lead, accountID, result)
	if err != nil {
		return Null, err
	}
	opportunityID, err := vm.convertLeadOpportunityID(convert, lead, accountID, contactID, result)
	if err != nil {
		return Null, err
	}
	storage.EnsureMutableObjectRecords(vm.Org, "Lead")
	updatedLeadState := vm.Org.Objects["Lead"]
	updatedLead := updatedLeadState.Records[storedLeadID]
	vm.recordIsolationJournalMutation("Lead", storedLeadID, updatedLead, true)
	if _, ok := leadState.Definition.Fields["IsConverted"]; ok {
		updatedLead.Fields["IsConverted"] = storage.BooleanValue(true)
	}
	if _, ok := leadState.Definition.Fields["ConvertedAccountId"]; ok {
		updatedLead.Fields["ConvertedAccountId"] = storage.IDValue(accountID)
	}
	if _, ok := leadState.Definition.Fields["ConvertedContactId"]; ok {
		updatedLead.Fields["ConvertedContactId"] = storage.IDValue(contactID)
	}
	if opportunityID != "" {
		if _, ok := leadState.Definition.Fields["ConvertedOpportunityId"]; ok {
			updatedLead.Fields["ConvertedOpportunityId"] = storage.IDValue(opportunityID)
		}
	}
	if _, ok := leadState.Definition.Fields["Status"]; ok {
		status := "Converted"
		if value, ok := databaseLeadConvertField(convert, "convertedStatus"); ok && value.Kind == ValueString && strings.TrimSpace(value.Text) != "" {
			status = value.Text
		}
		updatedLead.Fields["Status"] = storage.StringValue(status)
	}
	updatedLeadState.PutRecord(storedLeadID, updatedLead)
	vm.Org.Objects["Lead"] = updatedLeadState
	if triggerBackup != nil {
		failures, triggerErr := vm.runTriggers(triggerTimingAfter, "update", []storage.Record{updatedLead}, []storage.Record{oldLead}, result)
		if triggerErr != nil {
			vm.Org.Replace(*triggerBackup)
			return Null, dmlExceptionFromTriggerError("convertLead", triggerErr)
		}
		if hasDMLFailures(failures) {
			vm.Org.Replace(*triggerBackup)
			// Lead conversion reports the first trigger error as a Lead
			// validation error without field names (API 65 native capture).
			first := dmlResultErrors(failures[0])[0]
			failure := dml.Result{
				ID:         failures[0].ID,
				StatusCode: first.StatusCode,
				Error:      "Validation error on Lead: " + first.Message,
			}
			return Null, databaseDMLException("convertLead", []dml.Result{failure}, []string{"Lead"})
		}
	}
	row := Object("Database.LeadConvertResult")
	row.Fields["success"] = Bool(true)
	row.Fields["leadId"] = platformScalar("Id", string(leadID))
	row.Fields["accountId"] = platformScalar("Id", string(accountID))
	row.Fields["contactId"] = platformScalar("Id", string(contactID))
	if opportunityID == "" {
		row.Fields["opportunityId"] = Null
	} else {
		row.Fields["opportunityId"] = platformScalar("Id", string(opportunityID))
	}
	row.Fields["relatedPersonAccountId"] = Null
	row.Fields["errors"] = List()
	return row, nil
}

func (vm *VM) convertLeadAccountID(convert Value, lead storage.Record, result *Result) (storage.ID, error) {
	if value, ok := databaseLeadConvertField(convert, "accountId"); ok && isApexIDLikeValue(value) {
		id := storage.ID(scalarText(value))
		if existing, found := vm.findOrgRecord("Account", id); found {
			account := Object("Account")
			vm.setExplicitSObjectFieldValue(&account, "Id", value)
			changed := vm.copyLeadAddress(&account, existing, lead, "Billing")
			if vm.copyLeadFields(&account, existing, lead, leadConvertAccountFields) {
				changed = true
			}
			if changed {
				if err := vm.updateLeadConversionTarget(account, result); err != nil {
					return "", err
				}
			}
		}
		return id, nil
	}
	account := Object("Account")
	if value, ok := databaseLeadConvertField(convert, "accountRecord"); ok && value.Kind == ValueObject && !strings.EqualFold(value.Type, "SObject") {
		account = value
		account.Type = "Account"
	}
	if _, _, ok := objectFieldValue(account, "Name"); !ok {
		name := storageRecordStringField(lead, "Company")
		if name == "" {
			name = storageRecordStringField(lead, "LastName")
		}
		vm.setExplicitSObjectFieldValue(&account, "Name", String(name))
	}
	vm.copyLeadAddress(&account, storage.Record{}, lead, "Billing")
	vm.copyLeadFields(&account, storage.Record{}, lead, leadConvertAccountFields)
	results, err := vm.applyDML("insert", account, true, "", dml.Options{}, result)
	if err != nil {
		return "", err
	}
	if hasDMLFailures(results) {
		return "", databaseDMLException("convertLead", results, vm.dmlExceptionObjectTypes(account))
	}
	return results[0].ID, nil
}

func (vm *VM) convertLeadContactID(convert Value, lead storage.Record, accountID storage.ID, result *Result) (storage.ID, error) {
	if value, ok := databaseLeadConvertField(convert, "contactId"); ok && isApexIDLikeValue(value) {
		id := storage.ID(scalarText(value))
		contact := Object("Contact")
		vm.setExplicitSObjectFieldValue(&contact, "Id", value)
		changed := false
		if existing, found := vm.findOrgRecord("Contact", id); found {
			changed = vm.copyLeadAddress(&contact, existing, lead, "Mailing")
			if vm.copyLeadFields(&contact, existing, lead, leadConvertContactFields) {
				changed = true
			}
		}
		if databaseLeadConvertBool(convert, "overwriteLeadSource") {
			if source, exists := lead.GetField("LeadSource"); exists {
				vm.setExplicitSObjectFieldValue(&contact, "LeadSource", vmValueFromStorage(source))
				changed = true
			}
		}
		if changed {
			if err := vm.updateLeadConversionTarget(contact, result); err != nil {
				return "", err
			}
		}
		return id, nil
	}
	contact := Object("Contact")
	if value, ok := databaseLeadConvertField(convert, "contactRecord"); ok && value.Kind == ValueObject && !strings.EqualFold(value.Type, "SObject") {
		contact = value
		contact.Type = "Contact"
	}
	if _, _, ok := objectFieldValue(contact, "FirstName"); !ok {
		if first := storageRecordStringField(lead, "FirstName"); first != "" {
			vm.setExplicitSObjectFieldValue(&contact, "FirstName", String(first))
		}
	}
	if _, _, ok := objectFieldValue(contact, "LastName"); !ok {
		vm.setExplicitSObjectFieldValue(&contact, "LastName", String(storageRecordStringField(lead, "LastName")))
	}
	if _, _, ok := objectFieldValue(contact, "AccountId"); !ok {
		vm.setExplicitSObjectFieldValue(&contact, "AccountId", platformScalar("Id", string(accountID)))
	}
	vm.copyLeadAddress(&contact, storage.Record{}, lead, "Mailing")
	vm.copyLeadFields(&contact, storage.Record{}, lead, leadConvertContactFields)
	vm.copyLeadFields(&contact, storage.Record{}, lead, leadConvertContactFlags)
	results, err := vm.applyDML("insert", contact, true, "", dml.Options{}, result)
	if err != nil {
		return "", err
	}
	if hasDMLFailures(results) {
		return "", databaseDMLException("convertLead", results, vm.dmlExceptionObjectTypes(contact))
	}
	return results[0].ID, nil
}

func (vm *VM) updateLeadConversionTarget(target Value, result *Result) error {
	results, err := vm.applyDML("update", target, true, "", dml.Options{}, result)
	if err != nil {
		return err
	}
	if hasDMLFailures(results) {
		return databaseDMLException("convertLead", results, vm.dmlExceptionObjectTypes(target))
	}
	return nil
}

func (vm *VM) copyLeadAddress(target *Value, existing, lead storage.Record, prefix string) bool {
	fields := [...]string{"Street", "City", "State", "PostalCode", "Country"}
	changed := false
	for _, field := range fields {
		name := prefix + field
		_, current, present := objectFieldValue(*target, name)
		if !present {
			if stored, found := existing.GetField(name); found {
				current = vmValueFromStorage(stored)
			}
		}
		if current.Kind != ValueNull && !(current.Kind == ValueString && current.Text == "") {
			continue
		}
		if value, ok := lead.GetField(field); ok && value.Kind != storage.ValueNull {
			if value.Kind == storage.ValueString && value.String == "" {
				continue
			}
			vm.setExplicitSObjectFieldValue(target, prefix+field, vmValueFromStorage(value))
			changed = true
		}
	}
	return changed
}

func (vm *VM) convertLeadOpportunityID(convert Value, lead storage.Record, accountID, contactID storage.ID, result *Result) (storage.ID, error) {
	if databaseLeadConvertBool(convert, "doNotCreateOpportunity") {
		return "", nil
	}
	if value, ok := databaseLeadConvertField(convert, "opportunityId"); ok && isApexIDLikeValue(value) {
		return storage.ID(scalarText(value)), nil
	}
	opportunity := Object("Opportunity")
	if value, ok := databaseLeadConvertField(convert, "opportunityRecord"); ok && value.Kind == ValueObject && !strings.EqualFold(value.Type, "SObject") {
		opportunity = value
		opportunity.Type = "Opportunity"
	}
	if _, _, ok := objectFieldValue(opportunity, "Name"); !ok {
		name := storageRecordStringField(lead, "Company")
		if value, ok := databaseLeadConvertField(convert, "opportunityName"); ok && value.Kind == ValueString && strings.TrimSpace(value.Text) != "" {
			name = value.Text
		}
		if name == "" {
			name = storageRecordStringField(lead, "LastName")
		}
		vm.setExplicitSObjectFieldValue(&opportunity, "Name", String(name))
	}
	vm.copyLeadFields(&opportunity, storage.Record{}, lead, leadConvertOpportunityFields)
	if _, _, ok := objectFieldValue(opportunity, "AccountId"); !ok {
		vm.setExplicitSObjectFieldValue(&opportunity, "AccountId", platformScalar("Id", string(accountID)))
	}
	if _, _, ok := objectFieldValue(opportunity, "StageName"); !ok {
		vm.setExplicitSObjectFieldValue(&opportunity, "StageName", String("Prospecting"))
	}
	if _, _, ok := objectFieldValue(opportunity, "CloseDate"); !ok {
		vm.setExplicitSObjectFieldValue(&opportunity, "CloseDate", platformScalar("Date", vm.fakeNow.Format("2006-01-02")))
	}
	results, err := vm.applyDML("insert", opportunity, true, "", dml.Options{}, result)
	if err != nil {
		return "", err
	}
	if hasDMLFailures(results) {
		return "", databaseDMLException("convertLead", results, vm.dmlExceptionObjectTypes(opportunity))
	}
	opportunityID := results[0].ID
	storage.EnsureStandardObject(vm.Org, "OpportunityContactRole")
	role := Object("OpportunityContactRole")
	vm.setExplicitSObjectFieldValue(&role, "OpportunityId", platformScalar("Id", string(opportunityID)))
	vm.setExplicitSObjectFieldValue(&role, "ContactId", platformScalar("Id", string(contactID)))
	vm.setExplicitSObjectFieldValue(&role, "IsPrimary", Bool(true))
	roleResults, err := vm.applyDML("insert", role, true, "", dml.Options{}, result)
	if err != nil {
		return "", err
	}
	if hasDMLFailures(roleResults) {
		return "", databaseDMLException("convertLead", roleResults, vm.dmlExceptionObjectTypes(role))
	}
	return opportunityID, nil
}

func databaseLeadConvertField(convert Value, name string) (Value, bool) {
	_, value, ok := objectFieldValue(convert, name)
	return value, ok
}

func databaseLeadConvertBool(convert Value, name string) bool {
	value, ok := databaseLeadConvertField(convert, name)
	return ok && value.Kind == ValueBool && value.Bool
}

func databaseLeadConvertFailure(leadID, message string) Value {
	return databaseLeadConvertErrorResult(leadID, dml.Error{StatusCode: "INVALID_FIELD", Message: message})
}

func databaseLeadConvertErrorResult(leadID string, failure dml.Error) Value {
	row := Object("Database.LeadConvertResult")
	row.Fields["success"] = Bool(false)
	if leadID == "" {
		row.Fields["leadId"] = Null
	} else {
		row.Fields["leadId"] = platformScalar("Id", leadID)
	}
	row.Fields["accountId"] = Null
	row.Fields["contactId"] = Null
	row.Fields["opportunityId"] = Null
	row.Fields["relatedPersonAccountId"] = Null
	row.Fields["errors"] = List(databaseErrorValue(failure))
	return row
}

func databaseLeadConvertSuccess(value Value) bool {
	if value.Kind != ValueObject {
		return false
	}
	success, ok := value.Fields["success"]
	return ok && success.Kind == ValueBool && success.Bool
}

func findRecordByLooseID(object storage.ObjectState, id storage.ID) (storage.ID, storage.Record, bool) {
	if record, ok := object.Records[id]; ok {
		return id, record, true
	}
	wanted := strings.ToLower(string(id))
	for candidateID, record := range object.Records {
		candidate := strings.ToLower(string(candidateID))
		if candidate == wanted || strings.HasPrefix(wanted, candidate) || strings.HasPrefix(candidate, wanted) || apexIDTextEqual(candidate, wanted) {
			return candidateID, record, true
		}
	}
	return "", storage.Record{}, false
}

// Native lead conversion copies the standard mapped lead fields to the records
// it creates (org capture lead_convert_field_mapping, API 62 and 67). Fields the
// caller already set are kept. When the target record already exists, only a
// field that is empty there is filled. Description maps to the contact and not
// to the account or opportunity.
var (
	leadConvertAccountFields     = []string{"Phone", "Fax", "Website", "Industry", "AnnualRevenue", "NumberOfEmployees", "Rating"}
	leadConvertContactFields     = []string{"FirstName", "Salutation", "Title", "Email", "Phone", "MobilePhone", "Fax", "Description", "LeadSource"}
	leadConvertContactFlags      = []string{"HasOptedOutOfEmail", "DoNotCall", "HasOptedOutOfFax"}
	leadConvertOpportunityFields = []string{"LeadSource"}
)

func (vm *VM) copyLeadFields(target *Value, existing, lead storage.Record, fields []string) bool {
	changed := false
	for _, name := range fields {
		_, current, present := objectFieldValue(*target, name)
		if !present {
			if stored, found := existing.GetField(name); found {
				current = vmValueFromStorage(stored)
			}
		}
		if current.Kind != ValueNull && !(current.Kind == ValueString && current.Text == "") {
			continue
		}
		value, ok := lead.GetField(name)
		if !ok || value.Kind == storage.ValueNull || (value.Kind == storage.ValueString && value.String == "") {
			continue
		}
		vm.setExplicitSObjectFieldValue(target, name, vmValueFromStorage(value))
		changed = true
	}
	return changed
}
