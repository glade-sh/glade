package apextest

import (
	"path/filepath"
	"slices"
	"testing"
)

// NATIVE unnamed_child_relationship/org.tsv and standard_catalog_additions/org.tsv.
func TestChildNamesAndCompanionFieldMaps(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"ChildNames": `@IsTest private class ChildNames {
	@IsTest static void names() {
		for (Schema.ChildRelationship rel : User.SObjectType.getDescribe().getChildRelationships()) {
			if (rel.getChildSObject() == Contact.SObjectType) System.debug(rel.getRelationshipName() == null);
		}
		try { new User().getSObjects('Contacts'); System.debug('accepted'); }
		catch (SObjectException e) { System.debug('refused'); }
		System.debug(new Account().getSObjects('Contacts') == null);
	}
	@IsTest static void companion() {
		Map<String,Schema.SObjectField> fields = Schema.getGlobalDescribe().get('TimeSheetEntryChangeEvent').getDescribe().fields.getMap();
		System.debug(fields.size());
		Schema.DescribeFieldResult category = fields.get('Category').getDescribe();
		System.debug(category.getPicklistValues().size() + ',' + category.isCreateable());
	}
}`,
	})
	for tier, got := range map[string]map[string][]string{"interpreted": interpreted, "bound": bound} {
		for method, want := range map[string][]string{
			"names":     {"true", "true", "true", "refused", "true"},
			"companion": {"21", "13,false"},
		} {
			if !slices.Equal(got[method], want) {
				t.Errorf("%s %s: got %q, want %q", tier, method, got[method], want)
			}
		}
	}
}

// NATIVE child_rows_by_name_notes/org.tsv. Run the anonymous case on a
// fresh fixture so no earlier type lookup can make the relationship visible.
func TestEnhancedNotesWithoutPriorLookup(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "child_rows_by_name_notes")
	inBothTiers(t, func(t *testing.T) {
		for _, row := range readRouteRows(t, dir) {
			if row.fields["id"] != "caseNotesNew" {
				continue
			}
			api := row.fields["api"]
			f := newRouteRowsFixture(t, dir, api)
			if got, want := declaredTypeAnonymous(f, "caseNotesNew.apex"), row.fields["outcome"]; got != want {
				t.Errorf("API %s got %q, want %q", api, got, want)
			}
		}
	})
}
