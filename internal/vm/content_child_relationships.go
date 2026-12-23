package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

type contentChildRelationship struct {
	childObject  string
	relationship storage.Relationship
	describeOnly bool
}

const platformChildDescribeToken = "__platformChildDescribeToken"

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
	// A custom object's feed has its captured platform children, loaded or not.
	feed := storage.IsGeneratedFeedObject(definition)
	if storage.IsCustomSettingDefinition(definition) || !feed && !strings.HasSuffix(strings.ToLower(definition.APIName), "__c") {
		return nil
	}
	var out []contentChildRelationship
	storage.VisitPlatformChildRelationships(definition, func(child string, relationship storage.Relationship) {
		if _, loaded := vm.Org.Objects[child]; !loaded && !feed {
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

// custom_child_describe_tokens supplies the unnamed edges and change_event_describe their source API floors.
var unnamedCustomPlatformChildren = [...]struct {
	child, field string
	since        int
}{
	{"AIInsightValue", "SobjectLookupValueId", 0},
	{"AIRecordInsight", "TargetId", 0},
	{"ActivityRecurrence2", "WhatId", 0},
	{"ActivityRecurrence2Exception", "WhatId", 0},
	{"CollaborationGroupRecordChangeEvent", "RecordId", 62},
	{"ContentDistribution", "RelatedRecordId", 0},
	{"ContentDocumentLinkChangeEvent", "LinkedEntityId", 55},
	{"ContentVersion", "FirstPublishLocationId", 0},
	{"ContentVersionChangeEvent", "FirstPublishLocationId", 55},
	{"EmailMessageChangeEvent", "RelatedToId", 0},
	{"EventChangeEvent", "WhatId", 0},
	{"EventRelationChangeEvent", "RelationId", 0},
	{"FeedComment", "ParentId", 0},
	{"FeedItem", "ParentId", 0},
	{"FinanceBalanceSnapshotChangeEvent", "LegalEntityId", 0},
	{"FinanceBalanceSnapshotChangeEvent", "ReferenceEntityId", 0},
	{"FinanceTransactionChangeEvent", "DestinationEntityId", 0},
	{"FinanceTransactionChangeEvent", "LegalEntityId", 0},
	{"FinanceTransactionChangeEvent", "ParentReferenceEntityId", 0},
	{"FinanceTransactionChangeEvent", "ReferenceEntityId", 0},
	{"FinanceTransactionChangeEvent", "SourceEntityId", 0},
	{"FlowExecutionErrorEvent", "ContextRecordId", 0},
	{"FlowRecordRelation", "RelatedRecordId", 0},
	{"ProcessExceptionChangeEvent", "AttachedToId", 62},
	{"ProcessExceptionEvent", "AttachedToId", 0},
	{"ProcessInstanceChangeEvent", "TargetObjectId", 59},
	{"TaskChangeEvent", "WhatId", 0},
}

func (vm *VM) addUnnamedCustomPlatformChildren(out []contentChildRelationship, parent, sourceAPI string) []contentChildRelationship {
	sourceMajor, versioned := apexversion.Major(sourceAPI)
	for _, edge := range unnamedCustomPlatformChildren {
		// The loaded base can expose the edge even if global describe omits the event.
		base := strings.TrimSuffix(edge.child, "ChangeEvent")
		if base == "ActivityRecurrence2" || base == "ActivityRecurrence2Exception" {
			base = "Event" // Both recurrence types belong to the activity schema.
		}
		if _, loaded := vm.Org.Objects[base]; !loaded || (versioned && sourceMajor < edge.since) || !vm.allowsStandardObject(base) {
			continue
		}
		out = append(out, contentChildRelationship{
			childObject:  edge.child,
			relationship: storage.Relationship{Field: edge.field, ParentObjects: []string{parent}, Polymorphic: true},
			describeOnly: true,
		})
	}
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

func (vm *VM) childDescribeRelationshipVisible(parent, child string, relation storage.Relationship, api string) bool {
	// The native describe walk first exposes these staged-sharing edges at API 67.
	if strings.EqualFold(child, "ExtlRecShrStagedRecord") && apexversion.Before(api, 67) &&
		(strings.EqualFold(relation.Field, "AccountId") || strings.EqualFold(relation.Field, "ParentRecordId")) {
		return false
	}
	if !storage.CustomPlatformChildFieldVisible(parent, child, relation.Field, api) {
		return false
	}
	// A lookup the source version does not have gives its parent no child.
	if visible, captured := storage.StandardFeatureFieldVersion(child, relation.Field, api); captured && !visible {
		return false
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
