public class FqAnti {
    void a() {
        List<Contact> r = [SELECT Id FROM Contact WHERE Id NOT IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'];
        List<Contact> s = [SELECT Id FROM Contact WHERE NOT (Id IN (SELECT ContactId FROM OpportunityContactRole))];
        List<Contact> t = [SELECT Id FROM Contact WHERE (NOT Id IN (SELECT ContactId FROM OpportunityContactRole)) AND LastName = 'a'];
    }
}
