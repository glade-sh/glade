package apextest

import (
	"slices"
	"testing"
)

// NATIVE write_through_missing_parent/org.tsv, queriedParentNameParentEmpty,
// queriedParentIdParentEmpty and queriedNameParentEmpty.
func TestExplicitNullParentInPopulatedFields(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"ParentKeys": `@IsTest private class ParentKeys {
	@IsTest static void keys() {
		insert new Account(Name='sample');
		for (String field : new List<String>{'Name','ParentId','Parent.Name'}) {
			Account a = Database.query('SELECT ' + field + ' FROM Account LIMIT 1');
			a.Parent = null;
			try { a.Parent.Name = 'next'; } catch (NullPointerException e) {}
			System.debug(a.getPopulatedFieldsAsMap().containsKey('Parent'));
		}
	}
}`,
	})
	for tier, got := range map[string]map[string][]string{"interpreted": interpreted, "bound": bound} {
		if !slices.Equal(got["keys"], []string{"true", "true", "true"}) {
			t.Errorf("%s: populated keys %q", tier, got["keys"])
		}
	}
}
