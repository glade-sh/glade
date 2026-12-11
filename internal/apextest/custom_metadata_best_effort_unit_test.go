package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

func TestProjectMetadataBestEffortLoadKeepsParentBatch(t *testing.T) {
	for _, parent := range []string{"ShortParent", "FifteenCharsPar", "LongNamedParentRec"} {
		t.Run(parent, func(t *testing.T) {
			org := storage.NewOrgState()
			parentDefinition := storage.ObjectDefinition{APIName: "ParentRow__mdt", Fields: map[string]storage.Field{}}
			childDefinition := storage.ObjectDefinition{APIName: "ChildRow__mdt", Fields: map[string]storage.Field{
				"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"ParentRow__mdt"}, RelationshipName: "Parent__r"},
			}}
			storage.EnsureStandardObjectFields(&parentDefinition)
			storage.EnsureStandardObjectFields(&childDefinition)
			org.Objects[parentDefinition.APIName] = storage.ObjectState{Definition: parentDefinition}
			org.Objects[childDefinition.APIName] = storage.ObjectState{Definition: childDefinition}
			applyCustomMetadataRecordsBestEffort(&org, []schema.CustomMetadataRecord{
				{ObjectName: "ChildRow__mdt", DeveloperName: "Child", FullName: "ChildRow.Child", File: "child.xml", Values: []schema.CustomMetadataValue{{Field: "Parent__c", Value: parent}}},
				{ObjectName: "ParentRow__mdt", DeveloperName: parent, FullName: "ParentRow." + parent, File: "parent.xml"},
				{ObjectName: "UnknownRow__mdt", DeveloperName: "Stray", File: "stray.xml", Values: []schema.CustomMetadataValue{{Field: "Unknown__c", Value: "true"}}},
				{ObjectName: "UnknownRow__mdt", DeveloperName: "OtherStray", File: "other-stray.xml", Values: []schema.CustomMetadataValue{{Field: "OtherUnknown__c", Value: "true"}}},
			})
			parents, children := org.Objects["ParentRow__mdt"].Records, org.Objects["ChildRow__mdt"].Records
			if len(parents) != 1 || len(children) != 1 {
				t.Fatalf("parent/child counts: %d/%d", len(parents), len(children))
			}
			for _, child := range children {
				if _, present := parents[child.Fields["Parent__c"].ID]; !present {
					t.Fatalf("child parent reference %v does not resolve by developer name", child.Fields["Parent__c"])
				}
			}
		})
	}
}

func TestProjectMetadataBestEffortLoadDiscardsRejectedRelationship(t *testing.T) {
	org := storage.NewOrgState()
	parent := storage.ObjectDefinition{APIName: "Parent__mdt", Fields: map[string]storage.Field{}}
	child := storage.ObjectDefinition{APIName: "Child__mdt", Fields: map[string]storage.Field{
		"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"pkg__Parent__mdt"}, RelationshipName: "Parent__r"},
	}}
	storage.EnsureStandardObjectFields(&parent)
	storage.EnsureStandardObjectFields(&child)
	org.Objects[parent.APIName] = storage.ObjectState{Definition: parent}
	org.Objects[child.APIName] = storage.ObjectState{Definition: child}

	applyCustomMetadataRecordsBestEffort(&org, []schema.CustomMetadataRecord{
		{ObjectName: "Parent__mdt", DeveloperName: "Seed", File: "parent.xml"},
		{ObjectName: "Child__mdt", DeveloperName: "Accepted", File: "accepted.xml"},
		{ObjectName: "Child__mdt", DeveloperName: "Rejected", File: "rejected.xml", Values: []schema.CustomMetadataValue{{Field: "Parent__c", Value: "Seed"}}},
	})

	if got := len(org.Objects["Parent__mdt"].Records); got != 1 {
		t.Errorf("local parent count = %d, want 1", got)
	}
	children := org.Objects["Child__mdt"].Records
	if got := len(children); got != 1 {
		t.Errorf("child count = %d, want only the accepted child", got)
	}
	for _, record := range children {
		if got := record.Fields["DeveloperName"].String; got != "Accepted" {
			t.Errorf("unexpected child %q after retry", got)
		}
	}
}

func TestProjectMetadataBestEffortRetriesRemainingOccurrences(t *testing.T) {
	for _, tc := range []struct {
		name       string
		file       string
		reciprocal bool
	}{
		{name: "shared source path", file: "customMetadata/Row.Seed.md-meta.xml"},
		{name: "pathless reciprocal records", reciprocal: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			def := storage.ObjectDefinition{APIName: "Row__mdt", Fields: map[string]storage.Field{
				"Peer__c": {APIName: "Peer__c", Type: storage.FieldReference, ReferenceTo: []string{"Row__mdt"}},
			}}
			storage.EnsureStandardObjectFields(&def)
			org.Objects[def.APIName] = storage.ObjectState{Definition: def}
			row := func(name, peer string) schema.CustomMetadataRecord {
				record := schema.CustomMetadataRecord{ObjectName: def.APIName, DeveloperName: name, File: tc.file}
				if peer != "" {
					record.Values = []schema.CustomMetadataValue{{Field: "Peer__c", Value: peer}}
				}
				return record
			}
			records := []schema.CustomMetadataRecord{row("Seed", ""), row("Seed", "Missing")}
			if tc.reciprocal {
				records = []schema.CustomMetadataRecord{row("Rejected", "Missing"), row("Second", "First"), row("First", "Second")}
			}
			applyCustomMetadataRecordsBestEffort(&org, records)
			got := org.Objects[def.APIName].Records
			if len(got) != len(records)-1 {
				t.Fatalf("retained %d records, want %d", len(got), len(records)-1)
			}
			for _, record := range got {
				name := record.Fields["DeveloperName"].String
				if !tc.reciprocal {
					if name != "Seed" || record.Fields["Peer__c"].ID != "" {
						t.Fatalf("unexpected surviving record: %v", record.Fields)
					}
					continue
				}
				peer := got[record.Fields["Peer__c"].ID]
				if peer.ID == record.ID || peer.Fields["Peer__c"].ID != record.ID {
					t.Fatalf("%s lost its reciprocal relationship", name)
				}
			}
		})
	}
}
