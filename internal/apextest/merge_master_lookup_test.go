package apextest

import "testing"

// A master can look up to the record it absorbs. The merge re-links that
// lookup, and saving the master's own edits must not write the old Id back.
func TestSummaryMergeMasterLooksUpToDuplicate(t *testing.T) {
	files := summaryRepairFiles()
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    @IsTest static void account() {
        Account d = new Account(Name='d'); insert d;
        Account m = new Account(Name='m', ParentId=d.Id); insert m;
        m = [SELECT Id FROM Account WHERE Id=:m.Id];
        m.Description = 'edited';
        merge m d;
        System.assertEquals(1, [SELECT COUNT() FROM Account]);
        m = [SELECT Description, ParentId FROM Account];
        System.assertEquals('edited', m.Description);
        System.assertNotEquals(d.Id, m.ParentId);
    }
    @IsTest static void contact() {
        Contact d = new Contact(LastName='d'); insert d;
        Contact m = new Contact(LastName='m', ReportsToId=d.Id); insert m;
        Database.MergeResult r = Database.merge(m, d.Id, false);
        System.assert(r.isSuccess(), String.valueOf(r.getErrors()));
        System.assertEquals(1, [SELECT COUNT() FROM Contact]);
    }
}`
	checkSummaryCases(t, files, 2)
}
