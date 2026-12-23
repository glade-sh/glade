package storage

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// capturedReference is what Salesforce describes for a reference field where
// the generated catalog is incomplete.
type capturedReference struct {
	field string
	// targets lists every target in describe order. An org describes those it
	// has (capturedReferenceTargets). Nil leaves the catalog list alone.
	targets       []string
	cascadeDelete bool
}

var (
	capturedPartnerReferences = []capturedReference{
		{field: "AccountFromId", cascadeDelete: true},
		{field: "AccountToId", cascadeDelete: true},
		{field: "OpportunityId", cascadeDelete: true},
	}
	capturedProcessExceptionReferences = []capturedReference{{field: "AttachedToId", targets: []string{
		"CreditMemo", "FulfillmentOrder", "Invoice", "Order", "OrderItem",
		"OrderItemSummary", "OrderPaymentSummary", "OrderSummary", "Payment",
		"PaymentAuthorization", "PaymentGateway", "Refund", "ReturnOrder", "WebCart", "WebStore",
	}, cascadeDelete: true}}
	capturedWorkPlanReferences = []capturedReference{
		{field: "ParentRecordId", targets: []string{"ChangeRequest", "MessagingSession", "WorkOrder", "WorkOrderLineItem"}, cascadeDelete: true},
		{field: "WorkOrderId", cascadeDelete: true},
		{field: "WorkOrderLineItemId", cascadeDelete: true},
	}
	capturedOpportunityContactRoleReferences = []capturedReference{{field: "ContactId", cascadeDelete: true}}
	capturedWorkStepReferences               = []capturedReference{{field: "WorkPlanId", cascadeDelete: true}}
	capturedWorkOrderLineItemReferences      = []capturedReference{{field: "WorkOrderId", cascadeDelete: true}}
)

// capturedReferencesOf returns the captured references of an object.
// Captures: apextest opportunity_partner, the same at every API 50.0-68.0
// that has the field, and cascade_undelete for the work order details.
func capturedReferencesOf(object string) []capturedReference {
	switch {
	case stringsEqualFold(object, "AccountPartner"), stringsEqualFold(object, "OpportunityPartner"), stringsEqualFold(object, "Partner"):
		return capturedPartnerReferences
	case stringsEqualFold(object, "ProcessException"):
		return capturedProcessExceptionReferences
	case stringsEqualFold(object, "OpportunityContactRole"):
		return capturedOpportunityContactRoleReferences
	case stringsEqualFold(object, "WorkPlan"):
		return capturedWorkPlanReferences
	case stringsEqualFold(object, "WorkStep"):
		return capturedWorkStepReferences
	case stringsEqualFold(object, "WorkOrderLineItem"):
		return capturedWorkOrderLineItemReferences
	default:
		return nil
	}
}

func capturedReferenceHasTargets(object, field string) bool {
	return slices.ContainsFunc(capturedReferencesOf(object), func(reference capturedReference) bool {
		return reference.targets != nil && stringsEqualFold(reference.field, field)
	})
}

// capturedReferenceTargets keeps the targets that exist in an org with these
// features (reference_targets_by_shape/org.tsv, 50.0-68.0). No captured shape
// has ChangeRequest, so only an unspecified shape keeps it.
func capturedReferenceTargets(targets []string, featureSignature string) []string {
	if targets == nil {
		return nil
	}
	var org OrgState
	if featureSignature != "" {
		org.Features = strings.Split(featureSignature, ",")
	}
	if org.HasFeature(project.UnspecifiedStandardFieldShape) {
		return slices.Clone(targets)
	}
	return slices.DeleteFunc(slices.Clone(targets), func(target string) bool {
		switch target {
		case "ChangeRequest":
			return true
		case "OrderSummary", "OrderItemSummary", "OrderPaymentSummary":
			return !org.HasFeature("EnhancedCommerceOrders")
		}
		return !org.AllowsStandardObject(target)
	})
}

func applyCapturedReferences(definition *ObjectDefinition, featureSignature string) {
	for _, reference := range capturedReferencesOf(definition.APIName) {
		targets := capturedReferenceTargets(reference.targets, featureSignature)
		name, exists := ResolveFieldName(*definition, "", reference.field)
		if exists && targets != nil {
			field := definition.Fields[name]
			field.ReferenceTo = slices.Clone(targets)
			definition.Fields[name] = field
		}
		for i := range definition.Relations {
			relation := &definition.Relations[i]
			if !stringsEqualFold(relation.Field, reference.field) {
				continue
			}
			if targets != nil {
				relation.ParentObjects = slices.Clone(targets)
			}
			relation.CascadeDelete = relation.CascadeDelete || reference.cascadeDelete
		}
	}
}

func capturedReferencesNeedRepair(definition ObjectDefinition, featureSignature string) bool {
	for _, reference := range capturedReferencesOf(definition.APIName) {
		targets := capturedReferenceTargets(reference.targets, featureSignature)
		name, exists := ResolveFieldName(definition, "", reference.field)
		if exists && targets != nil && !slices.Equal(definition.Fields[name].ReferenceTo, targets) {
			return true
		}
		for _, relation := range definition.Relations {
			if !stringsEqualFold(relation.Field, reference.field) {
				continue
			}
			if targets != nil && !slices.Equal(relation.ParentObjects, targets) || reference.cascadeDelete && !relation.CascadeDelete {
				return true
			}
		}
	}
	return false
}
