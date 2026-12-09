package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Saved payment inserts report these required fields together, in object-specific order.
var paymentRequiredFields = map[materializedDMLObject][]string{
	"AlternativePaymentMethod": {"Status", "ProcessingMode"},
	"CardPaymentMethod":        {"Status", "ProcessingMode"},
	"DigitalWallet":            {"Status", "ProcessingMode"},
	"Payment":                  {"Amount", "Status", "Type", "ProcessingMode"},
	"PaymentAuthorization":     {"Amount", "Status", "ProcessingMode"},
	"PaymentAuthAdjustment":    {"PaymentAuthorizationId", "ProcessingMode", "Amount", "Status", "Type"},
	"Refund":                   {"Type", "ProcessingMode", "Amount", "Status"},
}

func (e *Engine) validateRequiredPaymentFields(definition storage.ObjectDefinition, record storage.Record) error {
	fields := paymentRequiredFields[materializedDMLObject(definition.APIName)]
	if len(fields) == 0 || e.ApexSourceVersion == "" {
		return nil
	}
	if definition.APIName == "AlternativePaymentMethod" && apexversion.Before(e.ApexSourceVersion, 54) {
		fields = []string{"Status"}
	}
	return missingStandardInsertFields(record, fields...)
}

func (e *Engine) validatePaymentProcessingMode(definition storage.ObjectDefinition, record storage.Record) error {
	if _, applies := paymentRequiredFields[materializedDMLObject(definition.APIName)]; !applies {
		return nil
	}
	mode, _ := record.GetField("ProcessingMode")
	salesforceMode := strings.EqualFold(mode.String, "Salesforce")
	if !salesforceMode && !strings.EqualFold(mode.String, "External") {
		return nil
	}

	// Both processing modes validate Status before any mode-specific rule.
	if status, _ := record.GetField("Status"); strings.TrimSpace(status.String) != "" {
		_, field, _ := storage.ResolveFieldDefinition(definition, e.Org.Namespace, "Status")
		if len(field.PicklistValues) != 0 && !restrictedPicklistValueAllowed(definition.APIName, "Status", field, status.String) {
			return labeledRestrictedPicklistValueError("Status", field, status.String)
		}
	}
	if !salesforceMode {
		return nil
	}
	if definition.APIName == "AlternativePaymentMethod" && apexversion.AtLeast(e.ApexSourceVersion, 51) &&
		apexversion.Before(e.ApexSourceVersion, 54) {
		return nil
	}
	return dmlErrorf("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", []string{"ProcessingMode"},
		"Salesforce is an invalid value for Processing Mode.")
}

// R5G2-11 checks the payment/authorization and refund/line dependencies after
// resolving the supplied lookups.
func (e *Engine) validatePaymentInsert(objectAPIName string, record storage.Record) error {
	switch {
	case strings.EqualFold(objectAPIName, "Payment"):
		paymentType, _ := record.GetField("Type")
		authorization, _ := record.GetField("PaymentAuthorizationId")
		if idFromStorageValue(authorization) != "" &&
			!strings.EqualFold(paymentType.String, "Capture") {
			return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{"PaymentAuthorizationId"},
				"Payment Authorization can exist only when Type is Capture")
		}
	case strings.EqualFold(objectAPIName, "Refund"):
		mode, _ := record.GetField("ProcessingMode")
		status, _ := record.GetField("Status")
		if strings.EqualFold(mode.String, "External") && strings.EqualFold(status.String, "Pending") {
			return dmlErrorf("INVALID_STATUS", []string{"Status"},
				"Processing mode External does not support status value Pending.")
		}
	case strings.EqualFold(objectAPIName, "RefundLinePayment"):
		refundRef, _ := record.GetField("RefundId")
		refundID := idFromStorageValue(refundRef)
		refundObjectName, _ := storage.ResolveObjectName(*e.Org, "Refund")
		_, refund, found := storage.LookupRecordByID(e.Org.Objects[refundObjectName].Records, refundID)
		status, _ := refund.GetField("Status")
		if found && !refund.System.IsDeleted && !strings.EqualFold(status.String, "Processed") {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", nil, "The refund's status must be processed")
		}
	}
	return nil
}
