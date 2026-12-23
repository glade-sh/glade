package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// TimeSheetEntry.ReferenceRecordId has no child relationship name, so no
// subquery can reach it from its parents.
// NATIVE TimeSheetEntry.ReferenceRecordId internal/apextest/testdata/conformance/standard_catalog_additions/org.tsv
func TestUnnamedChildRelationshipHasNoSubqueryName(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"Shift", "ResourceAbsence", "TimeSheetEntry"} {
		storage.EnsureStandardObject(&org, name)
	}
	for _, api := range []string{"60.0", "66.0", "68.0"} {
		org.APIVersion = api
		for _, parent := range []string{"Shift", "ResourceAbsence"} {
			if child, relation, ok := loadedChildRelationship(org, org.Objects[parent].Definition, "TimeSheetEntries"); ok {
				t.Errorf("%s %s.TimeSheetEntries resolved to %s.%s", api, parent, child, relation.Field)
			}
		}
	}
}

// Name on a polymorphic lookup is the target's own name field.
// NATIVE L2DriftQ.values internal/apextest/testdata/conformance/standard_catalog_additions/queries.tsv
func TestPolymorphicNameReadsTargetNameField(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"Shift", "ResourceAbsence", "Account"} {
		storage.EnsureStandardObject(&org, name)
	}
	polymorphic := storage.Relationship{Polymorphic: true}
	for object, want := range map[string]string{"Shift": "ShiftNumber", "ResourceAbsence": "AbsenceNumber", "Account": "Name"} {
		if got := polymorphicTargetField(polymorphic, org.Objects[object].Definition, "Name"); got != want {
			t.Errorf("%s Name reads %s, want %s", object, got, want)
		}
		if got := polymorphicTargetField(storage.Relationship{}, org.Objects[object].Definition, "Name"); got != "Name" {
			t.Errorf("%s Name through a plain lookup reads %s", object, got)
		}
	}
}
