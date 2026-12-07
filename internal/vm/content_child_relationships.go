package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

type contentChildRelationship struct {
	childObject  string
	relationship storage.Relationship
}

// Ordinary custom objects share the platform child catalog. Sparse local orgs
// only expose children whose object definitions are actually loaded.
func (vm *VM) contentChildRelationships(parentObject string) []contentChildRelationship {
	if vm == nil || vm.Org == nil {
		return nil
	}
	parentName, ok := vm.resolveObjectName(parentObject)
	if !ok {
		return nil
	}
	definition := vm.Org.Objects[parentName].Definition
	if storage.IsCustomSettingDefinition(definition) || !strings.HasSuffix(strings.ToLower(definition.APIName), "__c") {
		return nil
	}
	var out []contentChildRelationship
	storage.VisitPlatformChildRelationships(definition, func(child string, relationship storage.Relationship) {
		if _, loaded := vm.Org.Objects[child]; !loaded {
			return
		}
		// Captured deletion flags belong to the parent-side describe edge.
		switch relationship.ChildRelationship {
		case "AttachedContentDocuments", "Attachments", "CombinedAttachments", "ContentDocumentLinks",
			"DuplicateRecordItems", "FeedSubscriptionsForEntity", "Notes", "NotesAndAttachments",
			"ProcessExceptions", "ProcessInstances", "RecordActions", "RecordAssociatedGroups",
			"Shares", "TopicAssignments", "UserDefinedLabelAssignments":
			relationship.CascadeDelete = true
		}
		if relationship.Field == "LinkedEntityId" {
			relationship.ParentRelationship = "LinkedEntity"
		}
		out = append(out, contentChildRelationship{childObject: child, relationship: relationship})
		// Native describe exposes both fields under the same relationship name.
		switch relationship.ChildRelationship {
		case "FinanceBalanceSnapshots", "FinanceTransactions":
			relationship.Field = "LegalEntityId"
			out = append(out, contentChildRelationship{childObject: child, relationship: relationship})
		}
	})
	return out
}

// CASE_ACCESSOR_LOWER/UPPER and CD03 capture loaded child lists only. Keep the
// existing error/lazy-load behavior for unqueried and caller-constructed rows.
func (vm *VM) loadedContentChildRelationship(receiver Value, field string) bool {
	if _, queried := receiver.Fields[sobjectQueriedFieldsField]; !queried || !vm.queriedSObjectFieldsIncludes(receiver, field) {
		return false
	}
	_, value, loaded := objectFieldValue(receiver, field)
	if !loaded || value.Kind != ValueList {
		return false
	}
	for _, child := range vm.contentChildRelationships(receiver.Type) {
		if strings.EqualFold(field, child.relationship.ChildRelationship) {
			return true
		}
	}
	return false
}

// Source-version boundaries apply to describe even when the newer child object
// has already been loaded into the org. Bind the rule to the platform field so
// an authored relationship with the same name keeps its own metadata.
func (vm *VM) childDescribeRelationshipVisible(parent, child string, relation storage.Relationship, api string) bool {
	if strings.HasSuffix(strings.ToLower(parent), "__c") {
		switch child {
		case "ApprovalSubmission", "ApprovalWorkItem":
			if relation.Field == "RelatedRecordId" && apexversion.Before(api, 62) {
				return false
			}
		case "FlowOrchestrationWorkItem":
			if relation.Field == "RelatedRecordId" && apexversion.Before(api, 54) {
				return false
			}
		case "UserDefinedLabelAssignment":
			if relation.Field == "ItemId" && apexversion.Before(api, 54) {
				return false
			}
		}
	}
	// CD06A and CD06C establish the content edges on Account and ordinary custom objects.
	switch strings.ToLower(relation.ChildRelationship) {
	case "attachedcontentnotes", "contentdeliveries", "contentdocumentcontext", "contentversions", "userrelatedrecordcontents":
	default:
		return true
	}
	if vm == nil || vm.Org == nil {
		return true
	}
	parentName, ok := vm.resolveObjectName(parent)
	if !ok {
		return true
	}
	definition := vm.Org.Objects[parentName].Definition
	return !strings.EqualFold(definition.APIName, "Account") &&
		(storage.IsCustomSettingDefinition(definition) || !strings.HasSuffix(strings.ToLower(definition.APIName), "__c"))
}
