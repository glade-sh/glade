public class FqBind {
    void a(String n, Set<Id> ids) {
        List<Contact> r = [SELECT Id FROM Contact WHERE LastName = :n OR Id IN (SELECT ContactId FROM OpportunityContactRole)];
        List<Contact> s = [SELECT Id FROM Contact WHERE LastName = :missing OR Id IN (SELECT ContactId FROM OpportunityContactRole)];
        List<Contact> t = [SELECT Nope__c FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'];
    }
}
