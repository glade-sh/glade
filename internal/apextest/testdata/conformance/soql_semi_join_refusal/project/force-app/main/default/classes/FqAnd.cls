public class FqAnd {
    void a() {
        List<Contact> r = [SELECT Id FROM Contact WHERE LastName = 'a' AND (Id IN (SELECT ContactId FROM OpportunityContactRole) AND FirstName = 'b')];
        List<Contact> s = [SELECT Id FROM Contact WHERE (LastName = 'a' OR FirstName = 'b') AND Id IN (SELECT ContactId FROM OpportunityContactRole)];
    }
}
