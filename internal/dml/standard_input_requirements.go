package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// These requirements come from native DML captures. Describe can report the
// same fields as nillable, and these errors carry their own field lists.
type standardInputRequirement struct {
	anyOf   []string
	onClear bool
	code    string
	message string
	fields  []string
}

var standardInputRequirements = map[string]standardInputRequirement{
	"MobileSettingsAssignment": {
		anyOf: []string{"ProfileId"}, code: "FIELD_INTEGRITY_EXCEPTION",
		message: "No user profile specified. Select a profile to assign the settings to.: Profile ID",
		fields:  []string{"ProfileId"},
	},
	"ContentWorkspaceMember": {
		anyOf: []string{"ContentWorkspacePermissionId"}, onClear: true,
		code: "REQUIRED_FIELD_MISSING", message: "Required fields are missing: [ContentWorkspacePermissionId]", fields: []string{"ContentWorkspacePermissionId"},
	},
	"UserProvAccount": {
		anyOf: []string{"ExternalUserId"},
		code:  "FIELD_INTEGRITY_EXCEPTION", message: "Required parameter should not be null", fields: []string{"ExternalUserId"},
	},
	"UserProvAccountStaging": {
		anyOf: []string{"ExternalUserId"},
		code:  "FIELD_INTEGRITY_EXCEPTION", message: "Required parameter should not be null", fields: []string{"ExternalUserId"},
	},
	"Partner": {
		anyOf: []string{"OpportunityId", "AccountFromId"},
		code:  "FIELD_INTEGRITY_EXCEPTION", message: "Either opportunityID or accountFromID required", fields: []string{"OpportunityId", "AccountFromId"},
	},
	"DuplicateRecordSet": {
		anyOf: []string{"DuplicateRuleId"}, onClear: true,
		code: "REQUIRED_FIELD_MISSING", message: "Specify a value for the Duplicate Rule ID field.",
	},
	"CaseTeamTemplateMember": {
		anyOf: []string{"TeamRoleId"}, onClear: true,
		code: "INVALID_CROSS_REFERENCE_KEY", message: "invalid cross reference id",
	},
	"AuthorizationFormConsent": {
		anyOf: []string{"AuthorizationFormTextId"}, onClear: true,
		code: "FIELD_CUSTOM_VALIDATION_EXCEPTION", message: "Specify a valid value for Authorization Form Text and try again.",
	},
	"OpportunityLineItem": {
		anyOf: []string{"PricebookEntryId"},
		code:  "FIELD_INTEGRITY_EXCEPTION", message: "field integrity exception: PricebookEntryId, unknown (versions 3.0 and higher must specify pricebook entry id, others must specify product id)", fields: []string{"PricebookEntryId", "unknown"},
	},
	"ContentVersion": {
		anyOf: []string{"PathOnClient", "ContentUrl"},
		code:  "FIELD_INTEGRITY_EXCEPTION", message: "One of these fields must be set: PathOnClient, ContentUrl.",
	},
	"ContentDistribution": {
		anyOf: []string{"ContentVersionId"},
		code:  "FIELD_INTEGRITY_EXCEPTION", message: "The content delivery must be related to a document.", fields: []string{"ContentVersionId"},
	},
	"Image": {
		anyOf: []string{"Name", "Title"},
		code:  "FIELD_INTEGRITY_EXCEPTION", message: "Specify the name, title, or both.",
	},
	"Order": {
		anyOf: []string{"AccountId"}, onClear: true,
		code: "REQUIRED_FIELD_MISSING", message: "Select an account.",
	},
}

func validateStandardInputRequirement(objectName string, record storage.Record, patch *storage.Record) error {
	rule, exists := standardInputRequirements[objectName]
	if !exists || patch != nil && (!rule.onClear || !slices.ContainsFunc(rule.anyOf, patch.HasExplicitNull)) {
		return nil
	}
	for _, field := range rule.anyOf {
		value, supplied := record.GetField(field)
		if supplied && value.Kind != storage.ValueNull && (value.Kind != storage.ValueString || value.String != "") {
			return nil
		}
	}
	return dmlErrorf(rule.code, rule.fields, "%s", rule.message)
}

func (e *Engine) validateContentWorkspaceMemberInsert(record storage.Record) error {
	permissionErr := validateStandardInputRequirement(record.Object, record, nil)
	member, _ := record.GetField("MemberId")
	_, group, found := storage.LookupRecordByID(e.Org.Objects["Group"].Records, idFromStorageValue(member))
	groupType, _ := group.GetField("Type")
	if !found || group.System.IsDeleted || groupType.String == "" || strings.EqualFold(groupType.String, "Regular") {
		return permissionErr
	}
	// Organization groups and queues are not public groups. Native partial
	// DML reports the member error first and can also report the missing
	// permission on the same row.
	failure := dmlError{
		code:    "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY",
		fields:  []string{},
		message: "You can only add individual users or public groups as library members",
	}
	if permissionErr != nil {
		failure.additionalErrors = resultFromError("", permissionErr).Errors
	}
	return failure
}

func (e *Engine) validateStandardInsertInputs(record storage.Record, duplicateReportSet bool) error {
	if materializedDMLObject(record.Object) == "AssetAttribute" && e.SavedApexTest {
		noDefinitionOrValue := missingInsertField(record, "AttributeDefinitionId") && missingInsertField(record, "AttributeValue") && missingInsertField(record, "AttributePicklistValueId")
		noAsset := missingInsertField(record, "AssetId")
		switch {
		case noDefinitionOrValue && noAsset:
			return dmlErrorf("INVALID_API_INPUT", nil, "Enter an attribute definition, asset, and attribute value.")
		case noDefinitionOrValue:
			return dmlErrorf("INVALID_API_INPUT", nil, "Enter an attribute definition and attribute value.")
		case noAsset:
			return dmlErrorf("INVALID_API_INPUT", nil, "Enter an asset.")
		}
	}
	if record.Object == "ContentWorkspaceMember" {
		return e.validateContentWorkspaceMemberInsert(record)
	}
	if record.Object == "ContentVersion" {
		document, _ := record.GetField("ContentDocumentId")
		id := idFromStorageValue(document)
		if storage.ValidateID(id) == nil && !strings.HasPrefix(id.String(), storage.StandardKeyPrefix("ContentDocument")) &&
			storage.StandardKeyPrefixOwner(id.String()[:3]) != "" {
			// A resolved import keeps its stored identity. An ID for another known
			// object fails before the ContentVersion source-field requirement.
			if _, _, found := storage.LookupRecordByID(e.Org.Objects["ContentDocument"].Records, id); !found {
				return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"ContentDocumentId"},
					"Content Document ID: id value of incorrect type: %s", storage.ID18(id.String()))
			}
		}
	}
	if err := validateStandardInputRequirement(record.Object, record, nil); err != nil && !(duplicateReportSet && record.Object == "DuplicateRecordSet") {
		if record.Object == "OpportunityLineItem" {
			// Missing prices take precedence over a missing pricebook entry.
			unitPrice, hasUnitPrice := record.GetField("UnitPrice")
			totalPrice, hasTotalPrice := record.GetField("TotalPrice")
			if (!hasUnitPrice || unitPrice.Kind == storage.ValueNull) && (!hasTotalPrice || totalPrice.Kind == storage.ValueNull) {
				return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"TotalPrice"}, "field integrity exception: TotalPrice (total price must be specified)")
			}
			if err := missingStandardInsertFields(record, "OpportunityId"); err != nil {
				return err
			}
			// R5G2-16: multirow Apex saves report an explicit null as "unknown".
			if e.Options.ApexMultirowInput && record.HasExplicitNull("PricebookEntryId") {
				return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"unknown", "unknown"},
					"field integrity exception: unknown, unknown (versions 3.0 and higher must specify pricebook entry id, others must specify product id)")
			}
		}
		return err
	}
	switch record.Object {
	case "UserAppInfo":
		app, _ := record.GetField("AppDefinitionId")
		if idFromStorageValue(app) == "" {
			return dmlError{
				code: "MISSING_ARGUMENT", fields: []string{"AppDefinitionId"}, message: "The AppDefinition ID is not specified.",
				additionalErrors: []Error{{
					StatusCode: "INVALID_ARGUMENT_TYPE", Fields: []string{"AppDefinitionId"}, Message: "The app ID value null isn't an app's ID.",
				}},
			}
		}
	case "FeedAttachment":
		attachmentType, _ := record.GetField("Type")
		recordID, _ := record.GetField("RecordId")
		if attachmentType.String == "Content" && idFromStorageValue(recordID) == "" {
			if err := missingStandardInsertFields(record, "FeedEntityId"); err != nil {
				return err
			}
			return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"RecordId"}, "Required fields are missing: [RecordId]")
		}
	case "User":
		contact, _ := record.GetField("ContactId")
		if idFromStorageValue(contact) != "" {
			profileID, _ := record.GetField("ProfileId")
			_, profile, ok := storage.LookupRecordByID(e.Org.Objects["Profile"].Records, idFromStorageValue(profileID))
			userType, _ := profile.GetField("UserType")
			if ok && !profile.System.IsDeleted && strings.EqualFold(userType.String, "Standard") {
				return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", nil, "only portal users can be associated to a contact")
			}
		}
	case "Location":
		visitor, _ := record.GetField("VisitorAddressId")
		_, address, ok := storage.LookupRecordByID(e.Org.Objects["Address"].Records, idFromStorageValue(visitor))
		if ok && !address.System.IsDeleted {
			parent, _ := address.GetField("ParentId")
			if parentID := idFromStorageValue(parent); parentID != "" && !storage.IDsEqual(parentID, record.ID) {
				return dmlErrorf("INVALID_INPUT", nil, "The visitor address's parent must match this location.")
			}
		}
	case "UserProvAccount":
		user, _ := record.GetField("SalesforceUserId")
		if idFromStorageValue(user) == "" {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"SalesforceUserId"}, "Required parameter should not be null")
		}
	case "Asset":
		contactID, _ := record.GetField("ContactId")
		_, contact, ok := storage.LookupRecordByID(e.Org.Objects["Contact"].Records, idFromStorageValue(contactID))
		if ok {
			return validateAssetContactParent(contact)
		}
	case "OrderItem":
		original, _ := record.GetField("OriginalOrderItemId")
		if idFromStorageValue(original) == "" {
			return nil
		}
		orderID, _ := record.GetField("OrderId")
		_, order, ok := storage.LookupRecordByID(e.Org.Objects["Order"].Records, idFromStorageValue(orderID))
		if !ok || order.System.IsDeleted {
			return nil
		}
		reduction, _ := order.GetField("IsReductionOrder")
		if !reduction.Boolean {
			return nil
		}
		quantity, _ := record.GetField("Quantity")
		if number, ok := summaryNumericRat(quantity); ok && number.Sign() >= 0 {
			message := "Quantity must be less than zero"
			if number.Sign() == 0 {
				message = e.productIntegrityMessage(record, "Quantity", message)
			}
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"Quantity"}, "%s", message)
		}
	case "AccountPartner":
		opportunity, _ := record.GetField("OpportunityId")
		account, _ := record.GetField("AccountFromId")
		if idFromStorageValue(opportunity) != "" && idFromStorageValue(account) != "" {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"OpportunityId", "AccountFromId"}, "Cannot specify both Opportunity and AccountFrom")
		}
	case "AttributeDefinition":
		dataType, _ := record.GetField("DataType")
		picklist, _ := record.GetField("PicklistId")
		unit, _ := record.GetField("UnitOfMeasureId")
		if dataType.String == "Picklist" && idFromStorageValue(picklist) == "" {
			return dmlErrorf("INVALID_INPUT", []string{"PicklistId"}, "Select a picklist.")
		}
		if dataType.String != "" && dataType.String != "Picklist" && idFromStorageValue(picklist) != "" {
			return dmlErrorf("INVALID_INPUT", []string{"PicklistId"}, "Select a picklist only if you selected the picklist data type.")
		}
		if dataType.String != "" && dataType.String != "Number" && idFromStorageValue(unit) != "" {
			return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{"UnitOfMeasureId"}, "Select a unit only for the Number data type.")
		}
	case "Order":
		original, _ := record.GetField("OriginalOrderId")
		reduction, _ := record.GetField("IsReductionOrder")
		if idFromStorageValue(original) != "" && !reduction.Boolean {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", nil, "You can specify Original Order on reduction orders only.")
		}
	}
	return nil
}
