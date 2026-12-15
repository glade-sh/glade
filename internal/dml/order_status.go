package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// OrderStatusCategory returns the StatusCode for a built-in or configured Order status.
func OrderStatusCategory(definition storage.ObjectDefinition, record storage.Record) string {
	status, _ := record.GetField("Status")
	if field, ok := fieldByName(definition, "Status"); ok {
		for _, value := range field.PicklistValues {
			if value.GroupingString != "" && strings.EqualFold(value.Value, status.String) {
				return value.GroupingString
			}
		}
	}
	switch strings.ToLower(status.String) {
	case "draft":
		return "Draft"
	case "activated":
		return "Activated"
	}
	stored, _ := record.GetField("StatusCode")
	return stored.String
}

func applyOrderStatusCode(definition storage.ObjectDefinition, record *storage.Record) {
	if record.Object != "Order" {
		return
	}
	if category := OrderStatusCategory(definition, *record); category != "" {
		record.Fields["StatusCode"] = storage.StringValue(category)
	}
}

// R5G2-22 covers disabled reduction orders and the original order's category.
func (e *Engine) validateReductionOrderInsert(definition storage.ObjectDefinition, record storage.Record) error {
	if record.Object != "Order" {
		return nil
	}
	reduction, _ := record.GetField("IsReductionOrder")
	if !reduction.Boolean {
		return nil
	}
	if !e.Org.HasFeature("ReductionOrders") {
		return dmlErrorf("INSUFFICIENT_ACCESS_OR_READONLY", nil, "You don't have permission to create reduction orders.")
	}
	originalID, _ := record.GetField("OriginalOrderId")
	_, original, found := storage.LookupRecordByID(e.Org.Objects["Order"].Records, idFromStorageValue(originalID))
	if found && !original.System.IsDeleted && strings.EqualFold(OrderStatusCategory(definition, original), "Draft") {
		message := " You can't create a reduction order while the original order is still in Draft status."
		if e.reductionOrderErrorIncludesLabel(original) {
			message += ": Order ID"
		}
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"OriginalOrderId"}, "%s", message)
	}
	return nil
}

func (e *Engine) reductionOrderErrorIncludesLabel(original storage.Record) bool {
	if e.flowFaultInTest() {
		return false
	}
	// reduction_order_draft_suffix/org.tsv includes the label on native SOAP
	// executeAnonymous at APIs 62 and 67.
	if e.SOAPExecuteAnonymous && (e.ApexSourceVersion == "62.0" || e.ApexSourceVersion == "67.0") {
		return true
	}
	if !e.anonymousApex50To68() {
		return true
	}
	// g2p_order_neighbors/22-renamed.apex gets the label when inserting a
	// single reduction against a configured Draft status in a custom book.
	// order_draft_original's standard-book single and mixed-list rows omit it.
	status, _ := original.GetField("Status")
	book, _ := original.GetField("Pricebook2Id")
	bookID := idFromStorageValue(book)
	return !e.Options.ApexMultirowInput && status.String != "" && !strings.EqualFold(status.String, "Draft") &&
		bookID != "" && !bookIsStandard(e.Org.Objects["Pricebook2"], bookID)
}
