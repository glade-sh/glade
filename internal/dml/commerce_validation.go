package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

type commerceInsertRule struct {
	status  string
	message string
	fields  []string
	rejects func(*Engine, storage.Record) bool
}

var commerceInsertRules = map[string][]commerceInsertRule{
	"AttributeDefinition": {
		{
			status:  "INVALID_INPUT",
			message: "Select a picklist only if you selected the picklist data type.",
			fields:  []string{"PicklistId"},
			rejects: func(_ *Engine, record storage.Record) bool {
				dataType, _ := record.GetField("DataType")
				return commerceReference(record, "PicklistId") != "" && !strings.EqualFold(dataType.String, "Picklist")
			},
		},
		{
			status:  "INVALID_INPUT",
			message: "Select a picklist.",
			fields:  []string{"PicklistId"},
			rejects: func(_ *Engine, record storage.Record) bool {
				dataType, _ := record.GetField("DataType")
				return commerceReference(record, "PicklistId") == "" && strings.EqualFold(dataType.String, "Picklist")
			},
		},
		{
			status:  "INVALID_INPUT",
			message: "You can’t insert this attribute definition because the associated picklist is not active.",
			rejects: func(e *Engine, record storage.Record) bool {
				active, _ := record.GetField("IsActive")
				if !active.Boolean || !apexversion.AtLeast(e.ApexSourceVersion, 65) {
					return false
				}
				picklist, found := e.commerceParent(record, "PicklistId", "AttributePicklist")
				status, _ := picklist.GetField("Status")
				return found && !strings.EqualFold(status.String, "Active")
			},
		},
	},
	"AttributePicklistValue": {{
		status:  "INVALID_INPUT",
		message: "Looks like you don’t have access to the data type field of the selected picklist. Ask your Salesforce admin for help.",
		rejects: func(e *Engine, record storage.Record) bool {
			if !e.Options.ApexUserMode || commerceReference(record, "PicklistId") == "" {
				return false
			}
			_, found := fieldByName(e.Org.Objects["AttributePicklist"].Definition, "DataType")
			return !found
		},
	}},
	"ProductItem": {{
		status:  "INVALID_FIELD",
		message: "Product Item Location must be an inventory location.",
		fields:  []string{"LocationId"},
		rejects: func(e *Engine, record storage.Record) bool {
			location, found := e.commerceParent(record, "LocationId", "Location")
			flag, _ := location.GetField("IsInventoryLocation")
			return found && !flag.Boolean
		},
	}},
	"SerializedProduct": {
		{
			status:  "FIELD_INTEGRITY_EXCEPTION",
			message: "That product isn't serialized.",
			fields:  []string{"Product2Id"},
			rejects: func(e *Engine, record storage.Record) bool {
				product, found := e.commerceParent(record, "Product2Id", "Product2")
				flag, _ := product.GetField("IsSerialized")
				return found && !flag.Boolean
			},
		},
		{
			status:  "FIELD_INTEGRITY_EXCEPTION",
			message: "That product isn’t associated with that product item.",
			fields:  []string{"Product2Id"},
			rejects: func(e *Engine, record storage.Record) bool {
				item, found := e.commerceParent(record, "ProductItemId", "ProductItem")
				productID := commerceReference(record, "Product2Id")
				itemProductID := commerceReference(item, "Product2Id")
				return found && productID != "" && itemProductID != "" && !storage.IDsEqual(productID, itemProductID)
			},
		},
	},
	"ProductConsumed": {
		{
			status:  "FIELD_INTEGRITY_EXCEPTION",
			message: "One of Product Item and Price Book Entry must be selected.",
			fields:  []string{"Product2Id"},
			rejects: func(_ *Engine, record storage.Record) bool {
				return commerceReference(record, "ProductItemId") == "" && commerceReference(record, "PricebookEntryId") == ""
			},
		},
		{
			status:  "FIELD_INTEGRITY_EXCEPTION",
			message: "Work Order Line Item's Work Order must match this Work Order.",
			fields:  []string{"WorkOrderLineItemId"},
			rejects: func(e *Engine, record storage.Record) bool {
				line, found := e.commerceParent(record, "WorkOrderLineItemId", "WorkOrderLineItem")
				lineParent := commerceReference(line, "WorkOrderId")
				workOrder := commerceReference(record, "WorkOrderId")
				return found && lineParent != "" && workOrder != "" && !storage.IDsEqual(lineParent, workOrder)
			},
		},
	},
	"ProductWarrantyTerm": {{
		status:  "UNKNOWN_EXCEPTION",
		message: "Select either Covered Product or Covered Product Family.",
		fields:  []string{"CoveredProductId"},
		rejects: func(_ *Engine, record storage.Record) bool {
			family, _ := record.GetField("CoveredProductFamily")
			return commerceReference(record, "CoveredProductId") == "" && family.String == ""
		},
	}},
	"Order": {
		{
			status:  "REQUIRED_FIELD_MISSING",
			message: orderAccountRequired,
			rejects: func(_ *Engine, record storage.Record) bool {
				return commerceReference(record, "AccountId") == "" && commerceReference(record, "ContractId") == ""
			},
		},
		{
			status:  "INSUFFICIENT_ACCESS_OR_READONLY",
			message: "You don't have permission to create reduction orders.",
			rejects: func(e *Engine, record storage.Record) bool {
				reduction, _ := record.GetField("IsReductionOrder")
				return reduction.Boolean && !e.Org.HasFeature("ReductionOrders")
			},
		},
		{
			status:  "FIELD_INTEGRITY_EXCEPTION",
			message: "You can specify Original Order on reduction orders only.",
			rejects: func(_ *Engine, record storage.Record) bool {
				reduction, _ := record.GetField("IsReductionOrder")
				return commerceReference(record, "OriginalOrderId") != "" && !reduction.Boolean
			},
		},
	},
	"OrderItem": {{
		status:  "FIELD_INTEGRITY_EXCEPTION",
		message: "Quantity must be less than zero",
		fields:  []string{"Quantity"},
		rejects: func(e *Engine, record storage.Record) bool {
			if commerceReference(record, "OriginalOrderItemId") == "" {
				return false
			}
			order, found := e.commerceParent(record, "OrderId", "Order")
			reduction, _ := order.GetField("IsReductionOrder")
			if !found || !reduction.Boolean {
				return false
			}
			quantity, _ := record.GetField("Quantity")
			number, valid := summaryNumericRat(quantity)
			return valid && number.Sign() >= 0
		},
	}},
	"ReturnOrderLineItem": {{
		status:  "FIELD_INTEGRITY_EXCEPTION",
		message: "Enter a number greater than zero.",
		fields:  []string{"QuantityReturned"},
		rejects: func(_ *Engine, record storage.Record) bool {
			quantity, _ := record.GetField("QuantityReturned")
			number, valid := summaryNumericRat(quantity)
			return valid && number.Sign() <= 0
		},
	}},
	"Seller": {{
		status:  "INVALID_INPUT",
		message: sellerPartyRequired,
		rejects: func(_ *Engine, record storage.Record) bool {
			// PartyId is the only writable account/party lookup in the
			// captured Seller schema.
			return commerceReference(record, "PartyId") == ""
		},
	}},
}

func (e *Engine) validateCommerceInsert(record storage.Record) error {
	collect := record.Object == "SerializedProduct" && (e.anonymousApex50To68() || e.productValidationSavedRoute()) ||
		(record.Object == "ProductConsumed" || record.Object == "ProductWarrantyTerm") && e.anonymousApex50To68()
	var failures []Error
	for _, rule := range commerceInsertRules[record.Object] {
		if !rule.rejects(e, record) {
			continue
		}
		message := rule.message
		if e.AnonymousApex && record.Object == "ReturnOrderLineItem" {
			quantity, _ := record.GetField("QuantityReturned")
			if n, numeric := summaryNumericRat(quantity); numeric && n.Sign() < 0 {
				message = e.productIntegrityMessage(record, rule.fields[0], message)
			}
		}
		if !collect {
			return dmlErrorf(rule.status, rule.fields, "%s", message)
		}
		failures = append(failures, Error{StatusCode: rule.status, Fields: rule.fields, Message: message})
	}
	if len(failures) == 0 {
		return nil
	}
	if record.Object == "SerializedProduct" {
		slices.Reverse(failures)
	}
	if len(failures) == 2 && (record.Object == "SerializedProduct" || record.Object == "ProductConsumed") {
		for i := range failures {
			failure := &failures[i]
			failure.Message = e.productIntegrityMessage(record, failure.Fields[0], failure.Message)
		}
	}
	first := failures[0]
	if record.Object == "ProductWarrantyTerm" {
		failures = append(failures, Error{StatusCode: first.StatusCode, Fields: []string{"CoveredProductFamily"}, Message: first.Message})
	}
	return dmlError{code: first.StatusCode, fields: first.Fields, message: first.Message, additionalErrors: failures[1:]}
}

func (e *Engine) productValidationSavedRoute() bool {
	return e.SavedApexTest && (e.ApexSourceVersion == "62.0" || e.ApexSourceVersion == "67.0")
}

func (e *Engine) anonymousApex50To68() bool {
	return e.AnonymousApex && strings.HasSuffix(e.ApexSourceVersion, ".0") &&
		apexversion.AtLeast(e.ApexSourceVersion, 50) && apexversion.Before(e.ApexSourceVersion, 69)
}

func (e *Engine) productIntegrityMessage(record storage.Record, field, message string) string {
	if e.anonymousApex50To68() {
		if definition, found := fieldByName(e.Org.Objects[record.Object].Definition, field); found && definition.Label != "" {
			return message + ": " + definition.Label
		}
	}
	return message
}

func commerceReference(record storage.Record, field string) storage.ID {
	value, _ := record.GetField(field)
	return idFromStorageValue(value)
}

func (e *Engine) commerceParent(record storage.Record, field, object string) (storage.Record, bool) {
	_, parent, found := storage.LookupRecordByID(e.Org.Objects[object].Records, commerceReference(record, field))
	return parent, found && !parent.System.IsDeleted
}
