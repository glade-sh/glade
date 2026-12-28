package apextest

import (
	"slices"
	"testing"
)

// An Id that the platform hands to Apex is found in its list by the record's Id
// and by the 18 characters Apex shows, as in v0.5.4.
func TestMergeResultIdsAreFoundByRecordId(t *testing.T) {
	const source = `@IsTest private class MergeIds {
    @IsTest static void saved() {
        Account a = new Account(Name = 'quick');
        new ApexPages.StandardController(a).save();
        System.assert(new List<Object>{a.Id}.contains(a.Id), 'saved');
        System.assert(new List<Object>{a.Id}.contains(String.valueOf(a.Id)), 'saved text');
    }
    @IsTest static void found() {
        Account master = new Account(Name = 'master');
        Account duplicate = new Account(Name = 'duplicate');
        insert new List<Account>{master, duplicate};
        Contact c = new Contact(LastName = 'child', AccountId = duplicate.Id);
        insert c;
        Database.MergeResult result = Database.merge(master, duplicate);
        System.assert(result.getMergedRecordIds().contains(duplicate.Id), 'Id');
        System.assert(result.getMergedRecordIds().contains(String.valueOf(duplicate.Id)), 'text');
        System.assert(new Set<String>(result.getMergedRecordIds()).contains(duplicate.Id), 'set');
        List<Id> ids = new List<Id>();
        ids.addAll(result.getMergedRecordIds());
        System.assert(new Set<Id>(ids).contains(duplicate.Id), 'id set');
        System.assertEquals(duplicate.Id, result.getMergedRecordIds()[0]);
        System.assertEquals(18, String.valueOf(result.getMergedRecordIds()[0]).length());
        System.assert(result.getUpdatedRelatedIds().contains(c.Id), 'related');
        System.assert(result.getUpdatedRelatedIds().contains(String.valueOf(c.Id)), 'related text');
    }
}`
	root := writeApexProject(t, "67.0", map[string]string{"MergeIds": source})
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		said := runProgram(t, root, bound, bound)
		for _, method := range []string{"MergeIds.found", "MergeIds.saved"} {
			if got := said[method]; !slices.Equal(got, []string{"ends pass"}) {
				t.Errorf("%s %s: %q", tier, method, got)
			}
		}
	}
}
