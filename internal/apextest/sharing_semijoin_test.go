package apextest

import "testing"

// NATIVE job_sharing/org.tsv JlTW stdQSync and stdQIn, semi.
// A public outer object does not make the private inner object public.
func TestSharingInWhereSubqueries(t *testing.T) {
	runSharingCheck(t, `
 List<JsL__c> yes = [SELECT Name FROM JsL__c WHERE P__c IN (SELECT Id FROM JsP__c)];
 List<JsL__c> no = Database.query('SELECT Name FROM JsL__c WHERE P__c NOT IN (SELECT Id FROM JsP__c)');
 System.assertEquals(1,yes.size());
 System.assertEquals('lown',yes[0].Name);
 System.assertEquals(1,no.size());
 System.assertEquals('ladm',no[0].Name);
 System.assertEquals(1,[SELECT COUNT() FROM JsL__c WHERE P__c IN (SELECT Id FROM JsP__c)]);
 System.assertEquals(1,[SELECT COUNT() FROM JsP__c WHERE Id IN (SELECT P__c FROM JsL__c)]);
 System.assertEquals(3,[SELECT COUNT() FROM JsP__c WHERE Id NOT IN (SELECT P__c FROM JsL__c)]);
 `)
}
