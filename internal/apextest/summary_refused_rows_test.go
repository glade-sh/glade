package apextest

import "testing"

// NATIVE nested_rollup/org.tsv:10,82 and dml_row_order/org.tsv:12-19.
// A rejected row leaves the others a turn before rollback or retry.
func TestSummaryRefusedRows(t *testing.T) {
	files := summaryRepairFiles()
	const root = "force-app/main/default/"
	files[root+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(String mode, Boolean all) {
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        SrsumC__c a = new SrsumC__c(Name='a', P__c=p.Id, Amount__c=1);
        SrsumC__c b = new SrsumC__c(Name='b', P__c=p.Id, Amount__c=2);
        insert new List<SrsumC__c>{a,b};
        Sr.active = true;
        List<SrsumC__c> rows = new List<SrsumC__c>{
            new SrsumC__c(Id=b.Id, Mode__c=mode, Amount__c=20),
            new SrsumC__c(Id=a.Id, Amount__c=10)
        };
        if (all) {
            try { update rows; System.assert(false); }
            catch (DmlException ex) { System.assertEquals(0, ex.getDmlIndex(0)); }
        } else {
            Database.SaveResult[] results = Database.update(rows, false);
            System.assertEquals(false, results[0].isSuccess());
            System.assertEquals(a.Id, results[1].getId());
        }
        System.assertEquals(all ? 3 : 12, [SELECT R__c FROM SrsumP__c].R__c);
        System.assertEquals(all ? 1 : 2, Sr.runs);
    }
    @IsTest static void beforeAll() { check('before', true); }
    @IsTest static void beforePart() { check('before', false); }
    @IsTest static void afterAll() { check('bad', true); }
    @IsTest static void afterPart() { check('bad', false); }
    @IsTest static void ruleAll() { check('rule', true); }
    @IsTest static void rulePart() { check('rule', false); }
    @IsTest static void acceptedText() {
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        SrsumC__c a = new SrsumC__c(Name='a', P__c=p.Id); insert a;
        a.Mode__c = 'x'.repeat(20) + ' '; update a;
        a.Mode__c = 'x'.repeat(18) + '\r\ny'; update a;
        Database.DMLOptions options = new Database.DMLOptions();
        options.allowFieldTruncation = true;
        a.Mode__c = 'y'.repeat(21); a.setOptions(options); update a;
        System.assertEquals('y'.repeat(20), [SELECT Mode__c FROM SrsumC__c].Mode__c);
    }
}`
	checkSummaryCases(t, files, 7)
}
