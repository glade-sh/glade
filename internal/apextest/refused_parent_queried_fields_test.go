package apextest

import (
	"testing"
)

// A partial save whose parent refuses one row saves the others again. They keep
// the fields that the caller had queried.
func TestRowsSavedBesideARefusedParentKeepTheirQueriedFields(t *testing.T) {
	const api, xml = "62.0", `<?xml version="1.0" encoding="UTF-8"?>`
	const objects = "force-app/main/default/objects/Account/"
	index := flowRefsIndex(t, api, map[string]string{"RefusedParentTest": `@IsTest
private class RefusedParentTest {
    private static void run(Integer n) {
        List<Account> parents = new List<Account>{ new Account(Name = 'refuses'), new Account(Name = 'accepts') };
        insert parents;
        List<Opportunity> made = new List<Opportunity>();
        for (Integer i = 0; i < n; i++) {
            made.add(new Opportunity(Name = 'row ' + (1000 + i), StageName = 'Prospecting', CloseDate = Date.newInstance(2026, 1, 1), Amount = 1, AccountId = parents[i == 0 ? 0 : 1].Id));
        }
        insert made;
        List<Opportunity> rows = [SELECT Id, Name, Amount, AccountId, CreatedDate, LastModifiedDate, CreatedById FROM Opportunity ORDER BY Name];
        Datetime created = rows[1].CreatedDate;
        rows[0].Amount = 5000;
        for (Integer i = 1; i < n; i++) { rows[i].Amount = 2; }
        List<Database.SaveResult> results = Database.update(rows, false);
        System.assert(!results[0].isSuccess());
        for (Integer i = 1; i < n; i++) {
            System.assert(results[i].isSuccess(), 'row ' + i);
            System.assertEquals(made[i].Id, rows[i].Id);
            System.assertEquals(2, rows[i].Amount);
            System.assertEquals(created, rows[i].CreatedDate);
            System.assertNotEquals(null, rows[i].LastModifiedDate);
            System.assertEquals(UserInfo.getUserId(), rows[i].CreatedById);
        }
        System.assertEquals(n - 1, [SELECT COUNT() FROM Opportunity WHERE Amount = 2]);
    }
    @IsTest static void oneCall() { run(3); }
    @IsTest static void twoChunks() { run(201); }
}`}, map[string]string{
		objects + "fields/Total__c.field-meta.xml":                            xml + `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Total__c</fullName><label>Total</label><summarizedField>Opportunity.Amount</summarizedField><summaryForeignKey>Opportunity.AccountId</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type></CustomField>`,
		objects + "validationRules/Cap.validationRule-meta.xml":               xml + `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Cap</fullName><active>true</active><errorConditionFormula>Total__c &gt; 1000</errorConditionFormula><errorMessage>too much</errorMessage></ValidationRule>`,
		"force-app/main/default/triggers/OpportunityTrigger.trigger":          `trigger OpportunityTrigger on Opportunity (before insert, after insert, before update, after update) { Integer rows = Trigger.new.size(); }`,
		"force-app/main/default/triggers/OpportunityTrigger.trigger-meta.xml": "<ApexTrigger><apiVersion>" + api + "</apiVersion></ApexTrigger>",
	})
	ran := 0
	for _, suite := range Run(index, Options{SelectedClasses: []string{"RefusedParentTest"}, NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
			}
		}
	}
	if ran != 2 {
		t.Errorf("%d methods ran, want 2", ran)
	}
}
